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
	"sync"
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

func (s Settings) revision() (string, error) {
	s.Revision = ""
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
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > limit {
		return nil, fmt.Errorf("choose a non-empty regular file up to %d bytes", limit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) != info.Size() {
		return nil, errors.New("file size changed during read")
	}
	return data, err
}

func load(ctx context.Context, path string) (Settings, error) {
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
		return Settings{}, errors.New("invalid profile file, choose a .jive-profile exported by Studio")
	}
	if b.Version != 1 || !b.user() {
		return Settings{}, errors.New("unsupported profile version or identity")
	}
	rev, err := b.revision()
	if err != nil || rev != b.Revision {
		return Settings{}, errors.New("profile contents do not match the revision")
	}
	return b.Settings, b.validate(ctx)
}

type cachedProfile struct {
	path     string
	info     os.FileInfo
	settings Settings
}

// Order can redraw an intro, outro and current show from different revisions.
var active struct {
	sync.Mutex
	recent [3]cachedProfile
}

func resolveUser(dir string, ref Ref) (Settings, error) {
	if !ref.user() {
		return Settings{}, errors.New("invalid profile reference")
	}
	path := filepath.Join(dir, ref.Revision+".json")
	info, err := os.Lstat(path)
	if err != nil {
		return Settings{}, err
	}
	active.Lock()
	defer active.Unlock()
	for _, item := range active.recent {
		if item.path == path && item.settings.Ref == ref && os.SameFile(info, item.info) &&
			info.Size() == item.info.Size() && info.ModTime().Equal(item.info.ModTime()) {
			return item.settings, nil
		}
	}
	s, err := load(context.Background(), path)
	if err != nil {
		return Settings{}, err
	}
	if s.Ref != ref {
		return Settings{}, errors.New("installed profile does not match the project")
	}
	copy(active.recent[1:], active.recent[:])
	active.recent[0] = cachedProfile{path, info, s}
	return s, nil
}

type profileIndex struct {
	Settings
	Earlier []Settings `json:",omitempty"`
	Deleted bool       `json:",omitzero"`
}

func indices() ([]profileIndex, error) {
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
	var result []profileIndex
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".current")
		if !ok || !userID.MatchString(id) {
			continue
		}
		raw, err := read(filepath.Join(dir, entry.Name()), maxIndex)
		if err != nil {
			return nil, err
		}
		var s profileIndex
		if err := json.Unmarshal(raw, &s, json.RejectUnknownMembers(true)); err != nil || !s.user() || s.ID != id {
			return nil, fmt.Errorf("invalid profile index for %s", id)
		}
		for _, old := range s.Earlier {
			if !old.user() || old.ID != id {
				return nil, fmt.Errorf("invalid earlier revision for %s", id)
			}
		}
		result = append(result, s)
	}
	slices.SortFunc(result, func(a, b profileIndex) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}

// List returns just the names and references of the current user profiles.
func List() ([]Settings, error) {
	profiles, err := indices()
	var current []Settings
	for _, p := range profiles {
		if !p.Deleted {
			current = append(current, p.Settings)
		}
	}
	return current, err
}

// Earlier lists the other installed revisions available for handover.
func Earlier() ([]Settings, error) {
	profiles, err := indices()
	var earlier []Settings
	for _, p := range profiles {
		if !p.Deleted {
			earlier = append(earlier, p.Earlier...)
		}
	}
	return earlier, err
}

// Save creates a profile from an empty reference or edits the current revision.
func Save(ctx context.Context, s Settings) (Settings, error) {
	base := s.Ref
	if base == (Ref{}) {
		var id [16]byte
		rand.Read(id[:])
		s.ID = "user-" + hex.EncodeToString(id[:])
	} else if !base.user() {
		return Settings{}, errors.New("invalid profile reference")
	}
	if err := s.validate(ctx); err != nil {
		return Settings{}, err
	}
	rev, err := s.revision()
	if err != nil {
		return Settings{}, err
	}
	s.Revision = rev
	return install(ctx, s, base)
}

func Export(ref Ref) ([]byte, error) {
	if !ref.user() {
		return nil, errors.New("invalid profile reference")
	}
	s, err := Resolve(ref)
	if err != nil {
		return nil, err
	}
	return s.Encode()
}

func Import(ctx context.Context, path string) (Settings, error) {
	s, err := load(ctx, path)
	if err != nil {
		return Settings{}, err
	}
	return install(ctx, s, Ref{})
}

var installing sync.Mutex

// Delete hides the whole profile. Closed episodes can still need any revision.
func Delete(ref Ref) error {
	if !ref.user() {
		return errors.New("invalid profile reference")
	}
	installing.Lock()
	defer installing.Unlock()
	profiles, err := indices()
	if err != nil {
		return err
	}
	for _, p := range profiles {
		if p.Ref == ref && !p.Deleted {
			p.Deleted = true
			return p.write(true)
		}
	}
	return errors.New("profile changed, reopen it before deleting")
}

func install(ctx context.Context, s Settings, base Ref) (Settings, error) {
	installing.Lock()
	defer installing.Unlock()
	dir, err := directory()
	if err != nil {
		return Settings{}, err
	}
	profiles, err := indices()
	if err != nil {
		return Settings{}, err
	}
	var current profileIndex
	for _, other := range profiles {
		if other.ID == s.ID {
			current = other
		} else if !other.Deleted && nameKey(other.Name) == nameKey(s.Name) {
			return Settings{}, fmt.Errorf("a profile named %q already exists", other.Name)
		}
	}
	if base != (Ref{}) && (base != current.Ref || current.Deleted) {
		return Settings{}, errors.New("profile changed, reopen it before editing")
	}
	data, err := s.Encode()
	if err != nil {
		return Settings{}, err
	}
	if len(data) > maxBundle {
		return Settings{}, errors.New("profile exceeds 96 MiB")
	}
	if err := ctx.Err(); err != nil {
		return Settings{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Settings{}, err
	}
	err = publish(dir, s.Revision+".json", data, false)
	exists := errors.Is(err, os.ErrExist)
	if exists {
		if _, err := Resolve(s.Ref); err != nil {
			return Settings{}, err
		}
	} else if err != nil {
		return Settings{}, err
	}
	known := slices.IndexFunc(current.Earlier, func(old Settings) bool { return old.Ref == s.Ref })
	if current.Ref == s.Ref && current.Deleted {
		current.Deleted = false
		return s, current.write(true)
	}
	if current.Ref == s.Ref || (known >= 0 && base == (Ref{}) && !current.Deleted) {
		return s, nil
	}
	replace := current.ID != ""
	if known >= 0 {
		current.Earlier = slices.Delete(current.Earlier, known, known+1)
	}
	// Reimporting an installed revision repairs a handover, not the
	// producer's defaults. A deliberate edit can still revert to it.
	entry := Settings{Ref: s.Ref, Name: s.Name}
	if !replace || !exists || base != (Ref{}) || current.Deleted {
		current.Settings, entry = entry, current.Settings
	}
	if replace {
		current.Earlier = append(current.Earlier, entry)
	}
	current.Deleted = false
	return s, current.write(replace)
}

func (p profileIndex) write(replace bool) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	head, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if len(head) > maxIndex {
		return errors.New("profile index is full")
	}
	return publish(dir, p.ID+".current", head, replace)
}

// Revisions are immutable. Only the small picker entry can be replaced.
func publish(dir, name string, data []byte, replace bool) error {
	f, err := os.CreateTemp(dir, ".profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if replace {
		return os.Rename(f.Name(), path)
	}
	return os.Link(f.Name(), path)
}

const lastUsed = "last-used"

// Remember keeps the choice for new projects on this computer. Save only the
// identity, so that a new project starts with the latest revision.
func Remember(ref Ref) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return publish(dir, lastUsed, []byte(ref.ID), true)
}

// Last returns the profile chosen most recently, or none if it is
// deleted or unavailable. A missing profile must not block an import.
func Last() Settings {
	dir, err := directory()
	if err != nil {
		return Settings{}
	}
	id, err := os.ReadFile(filepath.Join(dir, lastUsed))
	if err != nil {
		return Settings{}
	}
	users, _ := List()
	for _, s := range users {
		if s.ID == string(id) {
			settings, _ := Resolve(s.Ref)
			return settings
		}
	}
	return Settings{}
}
