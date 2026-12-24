package render

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/sys/unix"
)

// Only the local receipt can identify an output. Nothing in a shared
// project or the destination directory confers permission to remove it.
type exportHistory struct {
	Project, Directory, MP3 string
	Files                   map[string]receipt
	Selection               *mp3Selection `json:",omitempty"`
	path                    string
}

// RecordedMP3 distinguishes a missing local file from measurements
// brought over in a project from another computer.
func RecordedMP3(s *review.Session) string {
	h, err := readExports(s)
	if err == nil && h.localTo(s) {
		if _, ok := h.Files[h.MP3]; ok {
			return h.MP3
		}
	}
	return ""
}

// VerifiedMP3 rejects a different file even if it has the same byte count
// and modification time as the export.
func VerifiedMP3(s *review.Session, path string) (ExportedFile, bool) {
	files, err := inspect(s, filepath.Dir(path), []string{".mp3"})
	if err != nil || len(files) == 0 {
		return ExportedFile{}, false
	}
	f := files[0]
	return f, f.Path == path && f.exists && f.Protected == ""
}

type receipt struct {
	Identity                 string
	Changed, Modified, Bytes int64
	Duration                 time.Duration
	Key                      string `json:",omitempty"`
}

// The video uses the same mix and chapters as MP3 but does not embed the
// publication date. Only a captioned movie depends on the transcript.
func movieKey(s review.Session, captions bool) string {
	p := Details(&s)
	p.PublishDate = ""
	s.Publication = &p
	key := s.MP3Key()
	if !captions {
		return key
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	_ = enc.Encode(s.Corrections)
	for _, track := range s.Tracks {
		_ = enc.Encode(track.Name)
		_ = enc.Encode(track.Words)
	}
	return fmt.Sprintf("%s:cc:%x", key, h.Sum(nil))
}

// PreviewMovie distinguishes an absent MP4 from an unverified or earlier
// file. Resetting caption approval on reopen does not invalidate a movie.
func PreviewMovie(s *review.Session, dir string, captions bool) (ExportedFile, bool) {
	files, err := inspect(s, dir, []string{".mp4"})
	if err != nil || !files[0].exists {
		return ExportedFile{}, false
	}
	f := files[0]
	cc := strings.Contains(f.Key, ":cc:")
	return f, f.Protected == "" && f.Key != "" && (!captions || cc) && f.Key == movieKey(*s, cc)
}

// Recheck the open descriptor so a replacement between inspection and
// playback cannot be decoded as the current export.
func (f ExportedFile) OpenMovie() (*os.File, error) {
	if f.Suffix != ".mp4" || f.Protected != "" || !f.exists {
		return nil, errors.New("not a verified MP4")
	}
	fd, err := unix.Open(f.Path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || fileStamp(&st) != f.stamp {
		_ = unix.Close(fd)
		return nil, locale.Error(i18n.Message{ID: "mp4-changed-since-inspection", Other: "MP4 changed since inspection"})
	}
	return os.NewFile(uintptr(fd), f.Path), nil
}

func projectLocation(s *review.Session) string {
	if path := s.ProjectPath(); path != "" {
		return path
	}
	return s.Tracks[0].File
}

// An export started before the first project save identifies the session
// by its first recording. The recording hashes and episode key still match.
func (h exportHistory) localTo(s *review.Session) bool { return startedFrom(s, h.Project) }

func startedFrom(s *review.Session, location string) bool {
	return location == projectLocation(s) || location == s.RecordingPath(0)
}

func readExports(s *review.Session) (exportHistory, error) {
	var h exportHistory
	dir, err := os.UserConfigDir()
	if err != nil {
		return h, err
	}
	h.path = filepath.Join(dir, "jive-studio", "exports", s.ExportKey()+".json")
	data, err := os.ReadFile(h.path)
	if err == nil {
		err = json.Unmarshal(data, &h)
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if h.Files == nil {
		h.Files = make(map[string]receipt)
	}
	return h, err
}

func (h exportHistory) save() error {
	dir := filepath.Dir(h.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".receipt-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := errors.Join(json.NewEncoder(f).Encode(h), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), h.path)
}

// Open each directory without following links. Keep the descriptor for
// the final operations so a parent rename cannot redirect a write.
func openFolder(dir string, create bool) (int, string, error) {
	if !filepath.IsAbs(dir) {
		return -1, "", locale.Error(i18n.Message{
			ID:    "choose-a-destination-folder-with-an-absolute-path",
			Other: "choose a destination folder with an absolute path",
		})
	}
	const flags = unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Open("/", flags, 0)
	if err != nil {
		return -1, "", err
	}
	for part := range strings.SplitSeq(filepath.Clean(dir), "/") {
		if part == "" {
			continue
		}
		next, err := unix.Openat(fd, part, flags, 0)
		if create && errors.Is(err, unix.ENOENT) {
			err = unix.Mkdirat(fd, part, 0o700)
			if err == nil || errors.Is(err, unix.EEXIST) {
				next, err = unix.Openat(fd, part, flags, 0)
			}
		}
		_ = unix.Close(fd)
		if err != nil {
			return -1, "", locale.Error(i18n.Message{
				ID:    "folder-with-links",
				Other: "choose a folder without symbolic links ({{.Folder}}): {{.Error}}",
			}, locale.With{"Folder": part, "Error": err})
		}
		fd = next
	}
	var folder unix.Stat_t
	if err := unix.Fstat(fd, &folder); err != nil {
		_ = unix.Close(fd)
		return -1, "", err
	}
	return fd, fileStamp(&folder).Identity, nil
}

type ExportedFile struct {
	Path, Suffix, Protected string
	Key                     string
	Bytes                   int64
	Modified                time.Time
	Duration                time.Duration
	stamp                   receipt
	folder                  string
	exists                  bool
}

func fileStamp(st *unix.Stat_t) receipt {
	return receipt{
		Identity: fmt.Sprintf("%d:%d", st.Dev, st.Ino),
		Changed:  st.Ctim.Nano(), Modified: st.Mtim.Nano(), Bytes: st.Size,
	}
}

func inspectFile(s *review.Session, fd int, path, suffix string, saved receipt) (ExportedFile, error) {
	f := ExportedFile{Path: path, Suffix: suffix}
	var st unix.Stat_t
	if fd >= 0 {
		err := unix.Fstatat(fd, filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW)
		if err == nil {
			f.exists = true
			f.stamp = fileStamp(&st)
			f.Bytes, f.Modified = st.Size, time.Unix(0, f.stamp.Modified)
			f.Duration, saved.Duration = saved.Duration, 0
			f.Key, saved.Key = saved.Key, ""
			switch {
			case st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1:
				f.Protected = locale.Say(i18n.Message{
					ID:          "link-or-non-regular-file",
					Description: "Why Studio does not replace a file, after \"Protected:\".",
					Other:       "Link or non-regular file",
				})
			case f.stamp != saved:
				f.Protected = locale.Say(i18n.Message{
					ID:          "not-a-verified-export",
					Description: "Why Studio does not replace a file, after \"Protected:\".",
					Other:       "Not a verified export",
				})
			}
		} else if !errors.Is(err, unix.ENOENT) {
			return f, err
		}
	}
	input := func(source string) bool {
		var src unix.Stat_t
		return source != "" && (filepath.Clean(source) == path ||
			f.exists && unix.Stat(source, &src) == nil && st.Dev == src.Dev && st.Ino == src.Ino)
	}
	if input(s.ProjectPath()) {
		f.Protected = locale.Say(i18n.Message{
			ID:          "protected-project",
			Description: "Why Studio does not replace a file, after \"Protected:\". The file is a project.",
			Other:       "Project",
		})
	}
	for i := range s.Tracks {
		if input(s.RecordingPath(i)) {
			f.Protected = locale.Say(i18n.Message{
				ID:          "protected-recording",
				Description: "Why Studio does not replace a file, after \"Protected:\". The file is a recording.",
				Other:       "Recording",
			})
		}
	}
	return f, nil
}

func inspect(s *review.Session, dir string, suffixes []string) ([]ExportedFile, error) {
	history, err := readExports(s)
	if err != nil {
		return nil, err
	}
	fd, folder, err := openFolder(dir, false)
	if err == nil {
		defer unix.Close(fd)
	} else if !errors.Is(err, unix.ENOENT) {
		return nil, err
	}
	base := Details(s).Base()
	var files []ExportedFile
	for _, ext := range suffixes {
		path := filepath.Join(dir, base+ext)
		f, err := inspectFile(s, fd, path, ext, history.Files[path])
		if err != nil {
			return nil, err
		}
		f.folder = folder
		files = append(files, f)
	}
	return files, nil
}

func ExportedFiles(s *review.Session, dir string) ([]ExportedFile, error) {
	files, err := inspect(s, dir, Files(Formats))
	var owned []ExportedFile
	for _, f := range files {
		if f.exists && f.Protected == "" {
			owned = append(owned, f)
		}
	}
	return owned, err
}

func DeleteExport(s *review.Session, f ExportedFile) error {
	if !f.exists || f.Protected != "" {
		return errors.New("not a verified export")
	}
	return f.commit(context.Background(), s, "", nil)
}

// A blank source means confirmed deletion. Encode in private storage,
// then stage the completed file on the destination filesystem.
func (f ExportedFile) commit(ctx context.Context, s *review.Session, source string, r *Result) error {
	dir, name := filepath.Dir(f.Path), filepath.Base(f.Path)
	fd, folder, err := openFolder(dir, f.folder == "")
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if f.folder != "" && folder != f.folder {
		return locale.Error(i18n.Message{
			ID:    "destination-folder-changed-check-files-again",
			Other: "destination folder changed, check files again",
		})
	}
	temp := ".export-" + rand.Text()
	replacing := source != "" && f.exists
	var newFile unix.Stat_t
	if source != "" {
		in, err := os.Open(source)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := unix.Openat(fd, temp, unix.O_CREAT|unix.O_EXCL|unix.O_WRONLY|unix.O_CLOEXEC, 0o600)
		if err != nil {
			return err
		}
		file := os.NewFile(uintptr(out), temp)
		defer func() {
			var tmp unix.Stat_t
			if unix.Fstatat(fd, temp, &tmp, unix.AT_SYMLINK_NOFOLLOW) == nil && tmp.Dev == newFile.Dev && tmp.Ino == newFile.Ino {
				_ = unix.Unlinkat(fd, temp, 0)
			}
		}()
		_, err = io.Copy(file, in)
		if err = errors.Join(err, unix.Fstat(out, &newFile), file.Close()); err != nil {
			return err
		}
		current, check, err := openFolder(dir, false)
		if err != nil {
			return err
		}
		_ = unix.Close(current)
		if check != folder {
			return locale.Error(i18n.Message{
				ID:    "destination-folder-changed-while-staging-the-file",
				Other: "destination folder changed while staging the file",
			})
		}
	}
	h, err := readExports(s)
	if err != nil {
		return err
	}
	if f.exists {
		lock, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		defer unix.Close(lock)
		if err = lockExport(lock); err != nil {
			return locale.Error(i18n.Message{ID: "file-in-use", Other: "file in use: {{.Error}}"}, locale.With{"Error": err})
		}
	}
	current, err := inspectFile(s, fd, f.Path, f.Suffix, h.Files[f.Path])
	if err != nil {
		return err
	}
	if current.Protected != "" || current.stamp != f.stamp || current.exists != f.exists {
		return locale.Error(i18n.Message{
			ID:    "file-changed",
			Other: "{{.File}} changed, check files again: {{.Error}}",
		}, locale.With{"File": name, "Error": os.ErrExist})
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if f.exists {
		// Exchange rather than overwriting. If the name changed after
		// inspection, the displaced file still exists and can be restored.
		if err := move(fd, name, temp, replacing); err != nil {
			return err
		}
		var old unix.Stat_t
		err := unix.Fstatat(fd, temp, &old, unix.AT_SYMLINK_NOFOLLOW)
		previous := fileStamp(&old)
		previous.Changed = f.stamp.Changed // Renaming changes ctime.
		if err != nil || previous != f.stamp || old.Nlink != 1 {
			return errors.Join(locale.Error(i18n.Message{ID: "file-changed-check", Other: "{{.File}} changed, check {{.Other}}"}, locale.With{"File": name, "Other": filepath.Join(dir, temp)}), err, move(fd, temp, name, replacing))
		}
	} else if err := move(fd, temp, name, false); err != nil {
		return err
	}
	var final unix.Stat_t
	if source != "" {
		err = unix.Fstatat(fd, name, &final, unix.AT_SYMLINK_NOFOLLOW)
		if err != nil || final.Dev != newFile.Dev || final.Ino != newFile.Ino || final.Size != newFile.Size || final.Mtim != newFile.Mtim {
			if replacing {
				err = errors.Join(err, move(fd, temp, name, true))
			}
			return errors.Join(locale.Error(i18n.Message{
				ID:    "file-changed-during-publication",
				Other: "{{.File}} changed during publication",
			}, locale.With{"File": name}), err)
		}
	}
	if f.exists {
		if err := unix.Unlinkat(fd, temp, 0); err != nil {
			return errors.Join(err, move(fd, temp, name, replacing))
		}
	}
	if source == "" {
		delete(h.Files, f.Path)
		return h.save()
	}
	r.Bytes = final.Size
	saved := fileStamp(&final)
	saved.Duration = r.Duration
	saved.Key = r.key
	h.Files[f.Path] = saved
	if !h.localTo(s) {
		h.MP3 = ""
	}
	h.Project, h.Directory = projectLocation(s), dir
	if f.Suffix == ".mp3" {
		h.MP3 = f.Path
	}
	if err := h.save(); err != nil {
		r.Warning = strings.TrimSpace(r.Warning + " " + locale.Say(i18n.Message{ID: "export-not-recorded", Other: "Could not record this export: {{.Error}}"}, locale.With{"Error": err}))
	}
	return nil
}
