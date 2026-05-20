package tabs

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/tiramission/oci-sync/internal/oci"
)

// BrowseModel lists OCI artifacts and supports search + selection.
type BrowseModel struct {
	remote     textinput.Model
	search     textinput.Model
	focused    int    // 0 = remote, 1 = search
	searchMode bool
	spinner    spinner.Model
	loading    bool
	loadErr    error
	artifacts  []oci.ArtifactInfo
	filtered   []oci.ArtifactInfo
	selected   int
}

// NewBrowse constructs the browse tab.
func NewBrowse() *BrowseModel {
	r := textinput.New()
	r.Placeholder = "registry.example.com/myrepo"
	r.Prompt = "> "

	s := textinput.New()
	s.Placeholder = "filter by tag, repo, or label substring"
	s.Prompt = "/ "

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return &BrowseModel{remote: r, search: s, spinner: sp}
}

func (*BrowseModel) ID() ID { return Browse }

func (m *BrowseModel) Init() tea.Cmd { return nil }

func (m *BrowseModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case BrowseListMsg:
		m.loading = false
		m.artifacts = msg.Artifacts
		m.loadErr = msg.Err
		m.applyFilter()
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		if m.remote.Focused() {
			switch msg.String() {
			case "esc":
				m.remote.Blur()
				return m, nil
			case "enter":
				m.remote.Blur()
				m.loading = true
				m.loadErr = nil
				return m, tea.Batch(m.spinner.Tick, listArtifacts(m.remote.Value()))
			}
			var cmd tea.Cmd
			m.remote, cmd = m.remote.Update(msg)
			return m, cmd
		}
		if m.search.Focused() {
			switch msg.String() {
			case "esc":
				m.search.Blur()
				m.search.SetValue("")
				m.applyFilter()
				return m, nil
			case "enter":
				m.search.Blur()
				return m, nil
			}
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			m.applyFilter()
			return m, cmd
		}
		switch msg.String() {
		case "e", "enter":
			m.remote.Focus()
			return m, textinput.Blink
		case "/":
			m.search.Focus()
			return m, textinput.Blink
		case "j", "down":
			if m.selected < len(m.filtered)-1 {
				m.selected++
			}
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "r":
			if m.remote.Value() != "" {
				m.loading = true
				m.loadErr = nil
				return m, tea.Batch(m.spinner.Tick, listArtifacts(m.remote.Value()))
			}
		}
	}
	return m, nil
}

func (m *BrowseModel) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if q == "" {
		m.filtered = m.artifacts
		m.selected = 0
		return
	}
	out := make([]oci.ArtifactInfo, 0, len(m.artifacts))
	for _, a := range m.artifacts {
		hay := strings.ToLower(a.Repo + " " + a.Tag + " " + a.Digest)
		for k, v := range a.Labels {
			hay += " " + strings.ToLower(k) + "=" + strings.ToLower(v)
		}
		if strings.Contains(hay, q) {
			out = append(out, a)
		}
	}
	m.filtered = out
	if m.selected >= len(out) {
		m.selected = 0
	}
}

func (m *BrowseModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 40 {
		contentWidth = 40
	}

	remoteLabel := t.Muted.Render("REMOTE")
	remoteInput := t.Input.Width(contentWidth - 12).Render(m.remote.View())
	if m.remote.Focused() {
		remoteInput = t.InputFocus.Width(contentWidth - 12).Render(m.remote.View())
	}
	remoteRow := lipgloss.JoinHorizontal(lipgloss.Top, remoteLabel, "  ", remoteInput)

	searchLabel := t.Muted.Render("SEARCH")
	searchInput := t.Input.Width(contentWidth - 12).Render(m.search.View())
	if m.search.Focused() {
		searchInput = t.InputFocus.Width(contentWidth - 12).Render(m.search.View())
	}
	searchRow := lipgloss.JoinHorizontal(lipgloss.Top, searchLabel, "  ", searchInput)

	var body string
	switch {
	case m.loading:
		body = t.AccentText.Render(m.spinner.View()) + "  " + t.Dim.Render("Listing artifacts…")
	case m.loadErr != nil:
		body = t.ErrText.Render("Error: " + m.loadErr.Error())
	case m.remote.Value() == "" && len(m.artifacts) == 0:
		body = t.Muted.Render("Enter a registry or repo above and press enter to list artifacts.")
	case len(m.filtered) == 0:
		body = t.Muted.Render("No artifacts match.")
	default:
		body = m.renderTable(ctx, contentWidth)
	}

	hint := t.Muted.Render("[e] edit remote · [/] search · [enter] focus · [r] refresh · [j/k] navigate")
	return strings.Join([]string{remoteRow, searchRow, "", body, "", hint}, "\n")
}

func (m *BrowseModel) renderTable(ctx Ctx, width int) string {
	t := ctx.Theme
	repoW := width / 3
	tagW := width / 5
	labelsW := width - repoW - tagW - 22
	if labelsW < 10 {
		labelsW = 10
	}

	header := lipgloss.JoinHorizontal(lipgloss.Top,
		t.TableHead.Width(repoW).Render("REPO"),
		t.TableHead.Width(tagW).Render("TAG"),
		t.TableHead.Width(6).Render("ENC"),
		t.TableHead.Width(10).Render("SIZE"),
		t.TableHead.Width(labelsW).Render("LABELS"),
	)
	rows := []string{header}
	for i, a := range m.filtered {
		repo := truncateMiddle(a.Repo, repoW-1)
		tag := truncateMiddle(a.Tag, tagW-1)
		enc := "no"
		if a.Encrypted {
			enc = "yes"
		}
		size := humanBytes(a.Size)
		labels := joinLabels(a.Labels)
		labels = truncateMiddle(labels, labelsW-1)

		cells := lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(repoW).Render(repo),
			lipgloss.NewStyle().Width(tagW).Render(tag),
			lipgloss.NewStyle().Width(6).Render(enc),
			lipgloss.NewStyle().Width(10).Render(size),
			lipgloss.NewStyle().Width(labelsW).Render(labels),
		)
		if i == m.selected {
			rows = append(rows, t.TableRowSel.Render("▸ "+cells))
		} else {
			rows = append(rows, "  "+t.TableCell.Render(cells))
		}
	}
	count := t.Muted.Render(fmt.Sprintf("%d artifact(s)", len(m.filtered)))
	return lipgloss.JoinVertical(lipgloss.Left, append(rows, "", count)...)
}

func joinLabels(m map[string]string) string {
	if len(m) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(m))
	for k, v := range m {
		if v == "" {
			parts = append(parts, k)
		} else {
			parts = append(parts, k+"="+v)
		}
	}
	return strings.Join(parts, ", ")
}

func humanBytes(n int64) string {
	const k = 1024
	switch {
	case n < k:
		return fmt.Sprintf("%dB", n)
	case n < k*k:
		return fmt.Sprintf("%.1fK", float64(n)/k)
	case n < k*k*k:
		return fmt.Sprintf("%.1fM", float64(n)/(k*k))
	default:
		return fmt.Sprintf("%.1fG", float64(n)/(k*k*k))
	}
}

func (m *BrowseModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit remote")),
		key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
	}
}

func (m *BrowseModel) InputFocused() bool {
	return m.remote.Focused() || m.search.Focused()
}
