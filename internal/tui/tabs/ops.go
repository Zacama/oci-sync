package tabs

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tiramission/oci-sync/internal/archive"
	"github.com/tiramission/oci-sync/internal/cache"
	"github.com/tiramission/oci-sync/internal/config"
	"github.com/tiramission/oci-sync/internal/crypto"
	"github.com/tiramission/oci-sync/internal/oci"
)

// ───── Push ──────────────────────────────────────────────────────────────

// PushParams describes a push operation initiated by a tab.
type PushParams struct {
	Origin     ID
	LocalPath  string
	RemoteRef  string
	Passphrase string
	LabelsRaw  string // user-entered "k=v,k=v" string
	Background context.Context
}

// PushDoneMsg signals push completion (success or failure).
type PushDoneMsg struct {
	OriginID  ID
	RemoteRef string
	Bytes     int
	Err       error
}

// Origin reports which tab initiated the push.
func (m PushDoneMsg) Origin() ID { return m.OriginID }

// PushStageMsg reports progress between push stages.
type PushStageMsg struct {
	OriginID ID
	Stage    string
}

// Origin reports which tab initiated the push.
func (m PushStageMsg) Origin() ID { return m.OriginID }

func doPush(p PushParams) tea.Cmd {
	return func() tea.Msg {
		labels := parseLabelString(p.LabelsRaw)
		data, err := archive.Pack(p.LocalPath)
		if err != nil {
			recordActivity(cache.ActivityPush, p.RemoteRef, p.LocalPath, err)
			return PushDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, Err: fmt.Errorf("pack: %w", err)}
		}
		encrypted := p.Passphrase != ""
		if encrypted {
			data, err = crypto.Encrypt(data, p.Passphrase)
			if err != nil {
				recordActivity(cache.ActivityPush, p.RemoteRef, p.LocalPath, err)
				return PushDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, Err: fmt.Errorf("encrypt: %w", err)}
			}
		}
		ctx := p.Background
		if ctx == nil {
			ctx = context.Background()
		}
		if err := oci.Push(ctx, data, p.RemoteRef, encrypted, labels); err != nil {
			recordActivity(cache.ActivityPush, p.RemoteRef, p.LocalPath, err)
			return PushDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, Err: fmt.Errorf("push: %w", err)}
		}
		recordActivity(cache.ActivityPush, p.RemoteRef, p.LocalPath, nil)
		return PushDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, Bytes: len(data)}
	}
}

// ───── Pull ──────────────────────────────────────────────────────────────

// PullParams describes a pull operation initiated by a tab.
type PullParams struct {
	Origin     ID
	RemoteRef  string
	LocalPath  string
	Passphrase string
	Background context.Context
}

// PullDoneMsg signals pull completion.
type PullDoneMsg struct {
	OriginID  ID
	RemoteRef string
	LocalPath string
	Err       error
}

func (m PullDoneMsg) Origin() ID { return m.OriginID }

// PullStageMsg reports progress between pull stages.
type PullStageMsg struct {
	OriginID ID
	Stage    string
}

func (m PullStageMsg) Origin() ID { return m.OriginID }

func doPull(p PullParams) tea.Cmd {
	return func() tea.Msg {
		ctx := p.Background
		if ctx == nil {
			ctx = context.Background()
		}
		encrypted, err := oci.IsEncrypted(ctx, p.RemoteRef)
		if err != nil {
			recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
			return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: fmt.Errorf("check encryption: %w", err)}
		}
		if encrypted && p.Passphrase == "" {
			err := fmt.Errorf("content is encrypted; provide a passphrase")
			recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
			return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: err}
		}
		result, err := oci.Pull(ctx, p.RemoteRef)
		if err != nil {
			recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
			return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: fmt.Errorf("pull: %w", err)}
		}
		data := result.Data
		if result.Encrypted {
			data, err = crypto.Decrypt(data, p.Passphrase)
			if err != nil {
				recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
				return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: fmt.Errorf("decrypt: %w", err)}
			}
		}
		if err := os.MkdirAll(p.LocalPath, 0o755); err != nil {
			recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
			return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: fmt.Errorf("mkdir: %w", err)}
		}
		if err := archive.Unpack(data, p.LocalPath); err != nil {
			recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, err)
			return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath, Err: fmt.Errorf("unpack: %w", err)}
		}
		recordActivity(cache.ActivityPull, p.RemoteRef, p.LocalPath, nil)
		return PullDoneMsg{OriginID: p.Origin, RemoteRef: p.RemoteRef, LocalPath: p.LocalPath}
	}
}

// ───── Browse / List ─────────────────────────────────────────────────────

// BrowseListMsg signals list completion.
type BrowseListMsg struct {
	Ref       string
	Artifacts []oci.ArtifactInfo
	Err       error
}

// Origin reports the originating tab.
func (m BrowseListMsg) Origin() ID { return Browse }

func listArtifacts(ref string) tea.Cmd {
	return func() tea.Msg {
		if strings.TrimSpace(ref) == "" {
			return BrowseListMsg{Ref: ref, Err: fmt.Errorf("remote is empty")}
		}
		artifacts, err := oci.List(context.Background(), ref)
		return BrowseListMsg{Ref: ref, Artifacts: artifacts, Err: err}
	}
}

// ───── Recent (activity cache) ───────────────────────────────────────────

type activitiesLoadedMsg struct {
	activities []cache.Activity
	err        error
}

func loadActivities() tea.Cmd {
	return func() tea.Msg {
		a, err := cache.GetRecentActivities(50)
		return activitiesLoadedMsg{activities: a, err: err}
	}
}

func clearActivities() tea.Cmd {
	return func() tea.Msg {
		_ = cache.ClearActivities()
		a, err := cache.GetRecentActivities(50)
		return activitiesLoadedMsg{activities: a, err: err}
	}
}

// ───── Aliases ───────────────────────────────────────────────────────────

type shortcutsLoadedMsg struct {
	shortcuts []config.ShortcutInfo
}

type shortcutSavedMsg struct {
	name string
	err  error
}

type shortcutRemovedMsg struct {
	name string
	err  error
}

func refreshShortcuts() tea.Cmd {
	return func() tea.Msg {
		return shortcutsLoadedMsg{shortcuts: config.GetAllShortcuts()}
	}
}

func addShortcut(name, repo string) tea.Cmd {
	return func() tea.Msg {
		err := config.UpsertShortcut(name, repo)
		return shortcutSavedMsg{name: name, err: err}
	}
}

func removeShortcut(name string) tea.Cmd {
	return func() tea.Msg {
		err := config.RemoveShortcut(name)
		return shortcutRemovedMsg{name: name, err: err}
	}
}

// ───── Labels ────────────────────────────────────────────────────────────

// LabelsLoadedMsg carries fetched manifest labels.
type LabelsLoadedMsg struct {
	Ref    string
	Labels map[string]string
	Err    error
}

func (m LabelsLoadedMsg) Origin() ID { return Labels }

// LabelsAppliedMsg signals a label set/unset completion.
type LabelsAppliedMsg struct {
	Ref     string
	Summary string
	Err     error
}

func (m LabelsAppliedMsg) Origin() ID { return Labels }

func loadLabels(ref string) tea.Cmd {
	return func() tea.Msg {
		artifacts, err := oci.List(context.Background(), trimTag(ref))
		if err != nil {
			return LabelsLoadedMsg{Ref: ref, Err: err}
		}
		_, tag := splitRefTag(ref)
		for _, a := range artifacts {
			if a.Tag == tag {
				out := map[string]string{}
				maps.Copy(out, a.Labels)
				return LabelsLoadedMsg{Ref: ref, Labels: out}
			}
		}
		return LabelsLoadedMsg{Ref: ref, Labels: map[string]string{}}
	}
}

func applyLabels(ref string, updates map[string]string, removeKeys []string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := oci.UpdateAnnotations(ctx, ref, updates, removeKeys)
		summary := summarizeLabelChange(updates, removeKeys)
		recordLabelActivity(ref, updates, removeKeys, err)
		return LabelsAppliedMsg{Ref: ref, Summary: summary, Err: err}
	}
}

func summarizeLabelChange(updates map[string]string, removeKeys []string) string {
	var parts []string
	for k, v := range updates {
		if v == "" {
			parts = append(parts, "set "+k)
		} else {
			parts = append(parts, fmt.Sprintf("set %s=%s", k, v))
		}
	}
	for _, k := range removeKeys {
		parts = append(parts, "unset "+k)
	}
	return strings.Join(parts, ", ")
}

func splitRefTag(ref string) (repo, tag string) {
	idx := strings.LastIndex(ref, ":")
	slash := strings.LastIndex(ref, "/")
	if idx > slash && idx > 0 {
		return ref[:idx], ref[idx+1:]
	}
	return ref, ""
}

func trimTag(ref string) string {
	r, _ := splitRefTag(ref)
	return r
}

// ───── Settings ──────────────────────────────────────────────────────────

// SettingsSavedMsg reports the result of saving the theme to disk.
type SettingsSavedMsg struct {
	Path string
	Err  error
}

func (m SettingsSavedMsg) Origin() ID { return Settings }

// ThemeApplyMsg asks the root model to apply a new theme immediately
// (without persisting). The root model handles this and re-renders.
type ThemeApplyMsg struct {
	Name string
}

func requestThemeApply(name string) tea.Cmd {
	return func() tea.Msg { return ThemeApplyMsg{Name: name} }
}

func saveTheme(name string) tea.Cmd {
	return func() tea.Msg {
		path, err := config.SetTUITheme(name)
		return SettingsSavedMsg{Path: path, Err: err}
	}
}

// ───── helpers ───────────────────────────────────────────────────────────

func parseLabelString(s string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		parts := strings.SplitN(p, "=", 2)
		if len(parts) == 1 {
			out[parts[0]] = ""
		} else {
			out[parts[0]] = parts[1]
		}
	}
	return out
}

func recordActivity(t cache.ActivityType, ref, local string, opErr error) {
	a := cache.Activity{
		Type:      t,
		Timestamp: time.Now(),
		RemoteRef: ref,
		LocalPath: local,
		Success:   opErr == nil,
	}
	if opErr != nil {
		a.Error = opErr.Error()
	}
	_ = cache.AddActivity(a)
}

func recordLabelActivity(ref string, updates map[string]string, removeKeys []string, opErr error) {
	labels := make([]string, 0, len(updates)+len(removeKeys))
	for k, v := range updates {
		if v == "" {
			labels = append(labels, k+"=")
		} else {
			labels = append(labels, k+"="+v)
		}
	}
	for _, k := range removeKeys {
		labels = append(labels, "-"+k)
	}
	a := cache.Activity{
		Type:      cache.ActivityLabel,
		Timestamp: time.Now(),
		RemoteRef: ref,
		Labels:    labels,
		Success:   opErr == nil,
	}
	if opErr != nil {
		a.Error = opErr.Error()
	}
	_ = cache.AddActivity(a)
}
