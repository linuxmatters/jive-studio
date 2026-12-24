package profile

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const (
	maxBundle = 96 << 20
	maxAsset  = 16 << 20
	maxIndex  = 1 << 20
)

type bundle struct {
	Version int
	Settings
}

var (
	userID = regexp.MustCompile("^user-[0-9a-f]{32}$")
	digest = regexp.MustCompile("^[0-9a-f]{64}$")
)

func (r Ref) user() bool {
	return userID.MatchString(r.ID) && digest.MatchString(r.Revision)
}

// The date stays out of the hash, which shows whether two copies are the same.
func (s Settings) revision() (string, error) {
	s.Revision, s.Updated = "", time.Time{}
	h := sha256.New()
	if err := json.MarshalWrite(h, bundle{1, s}, json.Deterministic(true)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ReadAsset reads one selected file. Only the bytes travel with the profile.
func ReadAsset(path string) ([]byte, error) {
	return read(path, maxAsset)
}

func read(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path) // #nosec G703 -- The producer chose this file, or a checked ID and hash name it.
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > limit {
		return nil, locale.Error(i18n.Message{
			ID:    "choose-a-file-up-to",
			One:   "choose a non-empty regular file up to {{.Count}} byte",
			Other: "choose a non-empty regular file up to {{.Count}} bytes",
		}, locale.With{"Count": limit})
	}
	f, err := os.Open(path) // #nosec G703 -- Checked above.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) != info.Size() {
		return nil, locale.Error(i18n.Message{ID: "file-size-changed-during-read", Other: "file size changed during read"})
	}
	return data, err
}

// Read opens a profile file without installing it.
func Read(ctx context.Context, path string) (Settings, error) {
	data, err := read(path, maxBundle)
	if err != nil {
		return Settings{}, err
	}
	return Decode(ctx, data)
}

// Encode returns the portable form, which a project and an exported file share.
func (s Settings) Encode() ([]byte, error) {
	return json.Marshal(bundle{1, s}, json.Deterministic(true))
}

// Decode checks every asset, because a project or profile can come from anyone.
func Decode(ctx context.Context, data []byte) (Settings, error) {
	var b bundle
	if err := json.Unmarshal(data, &b, json.RejectUnknownMembers(true)); err != nil {
		return Settings{}, locale.Error(i18n.Message{
			ID:    "invalid-profile-file-choose-a-jive-profile-exported",
			Other: "invalid profile file, choose a .jive-profile exported by Studio",
		})
	}
	if b.Version != 1 || !b.user() {
		return Settings{}, locale.Error(i18n.Message{
			ID:    "unsupported-profile-version-or-identity",
			Other: "unsupported profile version or identity",
		})
	}
	rev, err := b.revision()
	if err != nil || rev != b.Revision {
		return Settings{}, locale.Error(i18n.Message{ID: "the-profile-file-is-damaged", Other: "the profile file is damaged"})
	}
	return b.Settings, b.validate(ctx)
}

// Installed returns the name, language and date of a profile without its
// assets. The error is os.ErrNotExist if this computer does not have the profile.
func Installed(id string) (Settings, error) {
	dir, err := directory()
	if err != nil {
		return Settings{}, err
	}
	if !userID.MatchString(id) {
		return Settings{}, errors.New("invalid profile reference")
	}
	raw, err := read(filepath.Join(dir, id+".current"), maxIndex)
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(raw, &s); err != nil || !s.user() || s.ID != id {
		return Settings{}, fmt.Errorf("invalid profile index for %s", id)
	}
	return s, nil
}

// Load reads an installed profile with all its assets.
func Load(ctx context.Context, id string) (Settings, error) {
	current, err := Installed(id)
	if err != nil {
		return Settings{}, err
	}
	dir, err := directory()
	if err != nil {
		return Settings{}, err
	}
	s, err := Read(ctx, filepath.Join(dir, current.Revision+".json"))
	if err == nil && s.Ref != current.Ref {
		err = locale.Error(i18n.Message{
			ID:    "the-installed-profile-is-damaged",
			Other: "the installed profile is damaged",
		})
	}
	return s, err
}

// List returns just the names, languages and dates of the installed profiles.
func List() ([]Settings, error) {
	dir, err := directory()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []Settings
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".current")
		if !ok || !userID.MatchString(id) {
			continue
		}
		s, err := Installed(id)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	slices.SortFunc(result, func(a, b Settings) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}

// Save creates a profile from an empty reference or edits the installed one.
func Save(ctx context.Context, s Settings) (Settings, error) {
	if s.Ref == (Ref{}) {
		var id [16]byte
		rand.Read(id[:])
		s.ID = "user-" + hex.EncodeToString(id[:])
	} else if current, err := Installed(s.ID); err != nil || current.Ref != s.Ref {
		return Settings{}, locale.Error(i18n.Message{
			ID:    "profile-changed-reopen-it-before-editing",
			Other: "profile changed, reopen it before editing",
		})
	}
	if err := s.validate(ctx); err != nil {
		return Settings{}, err
	}
	rev, err := s.revision()
	if err != nil {
		return Settings{}, err
	}
	if rev != s.Revision || s.Updated.IsZero() {
		s.Revision, s.Updated = rev, time.Now().UTC().Truncate(time.Second)
	}
	return s, Install(s)
}

// Install replaces the installed version, whichever is newer. The caller asks
// the producer first when that would lose a newer one.
func Install(s Settings) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	profiles, err := List()
	if err != nil {
		return err
	}
	var replaced string
	for _, other := range profiles {
		if other.ID == s.ID {
			replaced = other.Revision
		} else if nameKey(other.Name) == nameKey(s.Name) {
			return locale.Error(i18n.Message{ID: "profile-exists", Other: "a profile named \"{{.Name}}\" already exists"}, locale.With{"Name": other.Name})
		}
	}
	data, err := s.Encode()
	if err != nil {
		return err
	}
	if len(data) > maxBundle {
		return locale.Error(i18n.Message{ID: "profile-exceeds-96-mib", Other: "profile exceeds 96 MiB"})
	}
	head, err := json.Marshal(Settings{Ref: s.Ref, Name: s.Name, Language: s.Language, Updated: s.Updated})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Until the small index names the new file, the old version stays in use.
	if err := publish(dir, s.Revision+".json", data); err != nil {
		return err
	}
	if err := publish(dir, s.ID+".current", head); err != nil {
		return err
	}
	if replaced != "" && replaced != s.Revision {
		_ = os.Remove(filepath.Join(dir, replaced+".json"))
	}
	return nil
}

// Delete removes the profile from this computer. Each project has its own copy.
func Delete(id string) error {
	current, err := Installed(id)
	if err != nil {
		return err
	}
	dir, err := directory()
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, id+".current")); err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, current.Revision+".json"))
}

func publish(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, ".profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync() // The previous version is about to go.
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

const lastUsed = "last-used"

// Remember keeps the choice for new projects on this computer. An empty ID
// starts them without a profile.
func Remember(id string) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return publish(dir, lastUsed, []byte(id))
}

// Last returns the name and date of the profile chosen most recently, or none
// if it is deleted. A missing profile must not block a new project.
func Last() Settings {
	dir, err := directory()
	if err != nil {
		return Settings{}
	}
	id, err := os.ReadFile(filepath.Join(dir, lastUsed))
	if err != nil {
		return Settings{}
	}
	s, err := Installed(string(id))
	if err != nil {
		return Settings{}
	}
	return s
}
