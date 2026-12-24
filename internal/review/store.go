package review

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/driver" // Registers "sqlite3".
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/sys/unix"
)

const (
	applicationID = 0x4A495645 // "JIVE" in ASCII.

	// JSON projects used versions 1 to 7.
	formatVersion = 8
	// Studio before this version refuses a profile with a spoken language. Only
	// a project with such a profile has it, so that earlier ones open the rest.
	languageVersion = 9

	// SQLite limits one value to 1,000,000,000 bytes, and a long recording
	// can pass that.
	blockSize = 1 << 20

	// SQLite locks bytes near 1 GiB. Lock one that no file reaches.
	lockByte = 1 << 62
)

// Levels, words and audio never change after preparation. Keep them apart
// from the edits, which every save rewrites.
const schema = `
CREATE TABLE project (
	id     INTEGER PRIMARY KEY CHECK (id = 1),
	title  TEXT NOT NULL,
	edits  TEXT NOT NULL,
	speech REAL NOT NULL -- Mean power, measured before the levels were rounded.
) STRICT;
CREATE TABLE tracks (
	position    INTEGER PRIMARY KEY,
	name        TEXT NOT NULL,
	file        TEXT NOT NULL, -- A path in the preparation cache, or just the original name.
	sha256      TEXT NOT NULL, -- The original recording, before any conversion.
	audio       TEXT NOT NULL, -- The hash in assets, or empty while the original FLAC is in use.
	duration_ms INTEGER NOT NULL,
	levels      BLOB NOT NULL, -- Little-endian int16, in hundredths of a decibel.
	words       TEXT NOT NULL,
	preparation TEXT NOT NULL
) STRICT;
CREATE TABLE assets (
	hash     TEXT NOT NULL,
	position INTEGER NOT NULL,
	data     BLOB NOT NULL,
	PRIMARY KEY (hash, position)
) STRICT;
CREATE TABLE profile (
	id       INTEGER PRIMARY KEY CHECK (id = 1),
	revision TEXT NOT NULL,
	data     BLOB NOT NULL
) STRICT;`

var errInUse = errors.New("the project is in use")

// Store is an open project, or the local preparation cache of one.
type store struct {
	path    string
	db      *sql.DB
	lock    *os.File
	version int64       // Changes when anything else writes to the file.
	profile profile.Ref // The copy in the file.
}

func openDatabase(path, mode string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode + "&_pragma=trusted_schema(off)"}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // Every reader and the next save take turns.
	return db, nil
}

func checkFormat(ctx context.Context, db *sql.DB, path string) error {
	var id, version int
	err := db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&id)
	if err == nil {
		err = db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version)
	}
	name := filepath.Base(path)
	switch {
	case errors.Is(err, sqlite3.NOTADB) || err == nil && id != applicationID:
		return locale.Error(i18n.Message{
			ID:    "not-a-project",
			Other: "{{.File}} is not a project, or an earlier version of Studio saved it",
		}, locale.With{"File": name})
	case err != nil:
		return locale.Error(i18n.Message{ID: "cannot-read", Other: "cannot read {{.File}}: {{.Error}}"}, locale.With{"File": name, "Error": err})
	case version > languageVersion:
		return locale.Error(i18n.Message{
			ID:    "newer-project",
			Other: "a newer version of Studio saved {{.File}}, update Studio to open it",
		}, locale.With{"File": name})
	case version < formatVersion:
		return fmt.Errorf("unsupported project version %d in %s", version, name)
	}
	return nil
}

func openStore(ctx context.Context, path string) (*store, error) {
	info, err := os.Lstat(path) // #nosec G703 -- The producer chose this project.
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, locale.Error(i18n.Message{
			ID:          "not-a-regular-file",
			Description: "For example a folder or a device.",
			Other:       "{{.File}} is not a regular file",
		}, locale.With{"File": path})
	}
	st := &store{path: path}
	st.lock, err = os.OpenFile(path, os.O_RDWR, 0) // #nosec G703 -- The producer chose this project.
	if err != nil {
		return nil, err
	}
	// SQLite unlocks between transactions. Hold a lock of our own for as long
	// as the project is open. The system releases it if Studio stops.
	hold := unix.Flock_t{Type: unix.F_WRLCK, Whence: io.SeekStart, Start: lockByte, Len: 1}
	err = unix.FcntlFlock(st.lock.Fd(), setLock, &hold)
	if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EACCES) {
		err = locale.Error(i18n.Message{ID: "project-in-use", Other: "{{.File}} is already open in Studio"}, locale.With{"File": filepath.Base(path), "Error": errInUse})
	}
	if err == nil {
		st.db, err = openDatabase(path, "rw")
	}
	if err == nil {
		err = checkFormat(ctx, st.db, path)
	}
	if err == nil {
		err = st.db.QueryRowContext(ctx, "PRAGMA data_version").Scan(&st.version)
	}
	if err != nil {
		_ = st.close()
		return nil, err
	}
	return st, nil
}

func (st *store) close() error {
	var err error
	if st.db != nil {
		err = st.db.Close()
	}
	return errors.Join(err, st.lock.Close())
}

// Create fills a temporary file and links it into place, so that it can
// neither replace another file nor leave part of a project behind. It returns
// the hash of each recording that the file holds. Embedding copies all of
// them. The preparation cache holds only those that need converting.
func (s *Session) create(ctx context.Context, path string, embed bool) ([]string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".jive-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if err := f.Close(); err != nil {
		return nil, err
	}
	hashes, err := s.fill(ctx, f.Name(), embed)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return hashes, os.Link(f.Name(), path)
}

func (s *Session) fill(ctx context.Context, path string, embed bool) (hashes []string, err error) {
	db, err := openDatabase(path, "rw")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // Does nothing after a commit.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA application_id=%d; PRAGMA user_version=%d;%s", applicationID, formatVersion, schema)); err != nil {
		return nil, err
	}
	for i, t := range s.Tracks {
		var audio string
		if embed || isWAV(t.File) {
			if audio, err = s.embed(ctx, tx, i); err != nil {
				return nil, err
			}
		}
		hashes = append(hashes, audio)
		file := t.File
		if embed {
			file = filepath.Base(file)
		}
		words, err := json.Marshal(t.Words)
		if err != nil {
			return nil, err
		}
		preparation, err := json.Marshal(t.Preparation)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO tracks VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			i, t.Name, file, s.recordingHashes[i], audio, t.Sound.DurationMS, packLevels(t.Sound.Levels), string(words), string(preparation)); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO project VALUES (1, '', '', ?)", s.SpeechPower()); err != nil {
		return nil, err
	}
	if err := s.writeEdits(ctx, tx, profile.Ref{}); err != nil {
		return nil, err
	}
	return hashes, tx.Commit()
}

// Embed copies FLAC as it is. WAV becomes FLAC, which halves the project.
func (s *Session) embed(ctx context.Context, tx *sql.Tx, i int) (string, error) {
	t, hash := s.Tracks[i], s.recordingHashes[i]
	src := t.Source()
	if held, ok := src.(asset); ok {
		hash = held.hash // Preparation has already converted it.
	} else if isWAV(t.File) {
		data, clipped, err := toFLAC(ctx, src)
		if err != nil {
			return "", err
		}
		if clipped {
			s.Clipped = append(s.Clipped, filepath.Base(t.File))
		}
		src, hash = media.Memory{Label: t.File, Data: data}, digest(data)
	}
	return hash, putAsset(ctx, tx, hash, src)
}

// Save replaces the edits in one transaction. After a crash, SQLite restores
// the previous save when the project next opens.
func (st *store) save(ctx context.Context, s *Session) error {
	disk, err := os.Lstat(st.path) // #nosec G703 -- The producer chose this project.
	if err != nil {
		return err
	}
	held, err := st.lock.Stat()
	if err != nil {
		return err
	}
	var version int64
	if err := st.db.QueryRowContext(ctx, "PRAGMA data_version").Scan(&version); err != nil {
		return err
	}
	if !os.SameFile(disk, held) || version != st.version {
		return locale.Error(i18n.Message{
			ID:          "project-changed-on-disk",
			Description: "Another program changed the file.",
			Other:       "project changed on disk: {{.File}}",
		}, locale.With{"File": st.path})
	}
	tx, err := st.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // Does nothing after a commit.
	if err := s.writeEdits(ctx, tx, st.profile); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	st.profile = s.profileRef()
	return nil
}

func (s *Session) profileRef() profile.Ref {
	if s.Publication == nil {
		return profile.Ref{}
	}
	return s.Publication.Profile.Ref
}

func (s *Session) writeEdits(ctx context.Context, tx *sql.Tx, stored profile.Ref) error {
	edits, err := json.Marshal(s.edits())
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE project SET title = ?, edits = ?", s.Title, string(edits)); err != nil {
		return err
	}
	for i, t := range s.Tracks {
		if _, err := tx.ExecContext(ctx, "UPDATE tracks SET name = ? WHERE position = ? AND name <> ?", t.Name, i, t.Name); err != nil {
			return err
		}
	}
	var show profile.Settings
	if s.Publication != nil {
		show = s.Publication.Profile
	}
	if show.Ref != stored {
		version := formatVersion
		if show.Language != "" {
			version = languageVersion
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", version)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM profile"); err != nil {
			return err
		}
		if show.ID != "" {
			data, err := show.Encode()
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO profile VALUES (1, ?, ?)", show.Revision, data); err != nil {
				return err
			}
		}
	}
	keep := []string{}
	for _, c := range s.Music.Clips() {
		if c == nil || c.suppliedBy(show) {
			continue
		}
		if err := putAsset(ctx, tx, c.SHA256, media.Memory{Label: c.Title, Data: c.data}); err != nil {
			return err
		}
		keep = append(keep, c.SHA256)
	}
	kept, err := json.Marshal(keep)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM assets WHERE hash NOT IN (SELECT audio FROM tracks) AND hash NOT IN (SELECT value FROM json_each(?))", string(kept))
	return err
}

// Load reads everything except the audio, which decoders read as they need it.
func (st *store) load(ctx context.Context) (*Session, error) {
	s := &Session{store: st}
	if err := s.readEdits(ctx, st.db); err != nil {
		return nil, err
	}
	st.profile = s.profileRef()
	rows, err := st.db.QueryContext(ctx, "SELECT name, file, sha256, audio, duration_ms, levels, words, preparation FROM tracks ORDER BY position")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Track
		var hash, audio, words, preparation string
		var levels []byte
		if err := rows.Scan(&t.Name, &t.File, &hash, &audio, &t.Sound.DurationMS, &levels, &words, &preparation); err != nil {
			return nil, err
		}
		if err := errors.Join(json.Unmarshal([]byte(words), &t.Words), json.Unmarshal([]byte(preparation), &t.Preparation)); err != nil {
			return nil, err
		}
		if t.Sound.Levels, err = unpackLevels(levels); err != nil {
			return nil, err
		}
		if audio != "" {
			t.audio = asset{db: st.db, hash: audio, label: t.File}
		}
		s.Tracks = append(s.Tracks, t)
		s.recordingHashes = append(s.recordingHashes, hash)
	}
	return s, rows.Err()
}

func (s *Session) readEdits(ctx context.Context, db *sql.DB) error {
	var data string
	if err := db.QueryRowContext(ctx, "SELECT title, edits, speech FROM project").Scan(&s.Title, &data, &s.speech); err != nil {
		return err
	}
	var e edits
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		return err
	}
	s.CueFrames, s.OriginFrame, s.StartFrame, s.EndFrame = e.CueFrames, e.OriginFrame, e.StartFrame, e.EndFrame
	s.Cuts, s.Kept, s.Ignored, s.Corrections = e.FrameCuts, e.Kept, e.Ignored, e.Corrections
	s.Music, s.Publication = e.Music, e.Publication
	var show profile.Settings
	var raw []byte
	switch err := db.QueryRowContext(ctx, "SELECT data FROM profile").Scan(&raw); {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	default:
		if show, err = profile.Decode(ctx, raw); err != nil {
			return err
		}
		if s.Publication == nil {
			return errors.New("profile without episode details")
		}
		s.Publication.Profile = show
	}
	for _, c := range s.Music.Clips() {
		if c == nil {
			continue
		}
		if c.data = clipData(show, c.SHA256); c.data == nil {
			var err error
			if c.data, err = (asset{db: db, hash: c.SHA256, label: c.Title}).read(ctx); err != nil {
				return err
			}
		}
	}
	return s.Music.Validate()
}

// ClipData finds a clip in the show's profile, so that the project holds the
// music only once.
func clipData(show profile.Settings, hash string) []byte {
	for _, track := range show.Music {
		if digest(track.Audio) == hash {
			return track.Audio
		}
	}
	return nil
}

func putAsset(ctx context.Context, tx *sql.Tx, hash string, src media.Source) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM assets WHERE hash = ?)", hash).Scan(&exists); err != nil || exists {
		return err
	}
	r, err := src.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	sum := sha256.New()
	block := make([]byte, blockSize)
	for position := 0; ; position++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.ReadFull(r, block)
		if n > 0 {
			sum.Write(block[:n])
			if _, err := tx.ExecContext(ctx, "INSERT INTO assets VALUES (?, ?, ?)", hash, position, block[:n]); err != nil {
				return err
			}
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return err
		}
	}
	if fmt.Sprintf("%x", sum.Sum(nil)) != hash {
		return locale.Error(i18n.Message{ID: "changed-while-saving", Other: "{{.File}} changed while saving"}, locale.With{"File": src.Name()})
	}
	return nil
}

// Asset is audio inside a project. It is a media.Source, so that decoders
// read it a block at a time.
type asset struct {
	db          *sql.DB
	hash, label string
}

func (a asset) Name() string { return a.label }

func (a asset) Open() (io.ReadSeekCloser, error) {
	r := &assetReader{asset: a, block: -1}
	return r, a.db.QueryRowContext(context.Background(), "SELECT coalesce(sum(length(data)), 0) FROM assets WHERE hash = ?", a.hash).Scan(&r.size)
}

func (a asset) check(ctx context.Context) error {
	r, err := a.Open()
	if err != nil {
		return err
	}
	sum := sha256.New()
	for block := make([]byte, blockSize); ; {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := r.Read(block)
		sum.Write(block[:n])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
	}
	if fmt.Sprintf("%x", sum.Sum(nil)) != a.hash {
		return locale.Error(i18n.Message{
			ID:    "damaged-no-match",
			Other: "the project is damaged: {{.File}} does not match its recording",
		}, locale.With{"File": a.label})
	}
	return nil
}

func (a asset) read(ctx context.Context) ([]byte, error) {
	if err := a.check(ctx); err != nil {
		return nil, err
	}
	r, err := a.Open()
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}

type assetReader struct {
	asset
	size, at, block int64
	data            []byte
}

func (r *assetReader) Read(p []byte) (int, error) {
	if r.at >= r.size {
		return 0, io.EOF
	}
	if block := r.at / blockSize; block != r.block {
		if err := r.db.QueryRowContext(context.Background(), "SELECT data FROM assets WHERE hash = ? AND position = ?", r.hash, block).Scan(&r.data); err != nil {
			return 0, err
		}
		r.block = block
	}
	from := r.at % blockSize
	if from >= int64(len(r.data)) {
		return 0, locale.Error(i18n.Message{
			ID:    "damaged-part-missing",
			Other: "the project is damaged: part of {{.File}} is missing",
		}, locale.With{"File": r.label})
	}
	n := copy(p, r.data[from:])
	r.at += int64(n)
	return n, nil
}

func (r *assetReader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += r.at
	case io.SeekEnd:
		offset += r.size
	}
	if offset < 0 {
		return 0, errors.New("seek before the start of the audio")
	}
	r.at = offset
	return offset, nil
}

func (*assetReader) Close() error { return nil }

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func roundLevel(level float64) int16 { return int16(math.Round(level * 100)) }

func packLevels(levels []float64) []byte {
	data := make([]byte, 0, 2*len(levels))
	for _, level := range levels {
		data = binary.LittleEndian.AppendUint16(data, uint16(roundLevel(level))) // #nosec G115 -- Keep the sign bit.
	}
	return data
}

func unpackLevels(data []byte) ([]float64, error) {
	if len(data)%2 != 0 {
		return nil, errors.New("incomplete sound levels")
	}
	levels := make([]float64, len(data)/2)
	for i := range levels {
		levels[i] = float64(int16(binary.LittleEndian.Uint16(data[2*i:]))) / 100 // #nosec G115 -- Restore the sign bit.
	}
	return levels, nil
}
