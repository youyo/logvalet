package cli

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/youyo/logvalet/internal/backlog"
	"github.com/youyo/logvalet/internal/domain"
)

type ActivityChangesCmd struct {
	Project string `required:"" help:"Backlog project key" env:"LOGVALET_PROJECT"`
	Init    bool   `help:"start at the latest activity without returning history"`
	Cursor  string `help:"next_cursor from the previous response"`
	Limit   int    `default:"98" help:"maximum activities consumed per page (1-98)"`
}
type changesResult struct {
	Changes    []issueChange `json:"changes"`
	NextCursor string        `json:"next_cursor"`
	HasMore    bool          `json:"has_more"`
}
type issueChange struct {
	IssueKey      string   `json:"issue_key"`
	URL           string   `json:"url"`
	ActivityIDs   []int64  `json:"activity_ids"`
	Comments      int      `json:"comments"`
	ChangedFields []string `json:"changed_fields"`
}

func (c *ActivityChangesCmd) Run(g *GlobalFlags) error {
	rc, err := buildRunContext(g)
	if err != nil {
		return err
	}
	base := rc.Config.BaseURL
	if base == "" {
		base = "https://" + rc.Config.Space + ".backlog.com"
	}
	result, err := c.fetch(context.Background(), rc.Client, base)
	if err != nil {
		return err
	}
	return rc.Renderer.Render(os.Stdout, result)
}

type activityCursor struct {
	Scope string `json:"scope"`
	Last  int    `json:"last"`
}

func activityBase(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("invalid Backlog base URL")
	}
	u.Host = strings.ToLower(u.Host)
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		u.Host = strings.TrimSuffix(u.Host, ":"+u.Port())
	}
	return strings.TrimRight(u.String(), "/"), nil
}

var activityProjectKey = regexp.MustCompile("^[A-Z0-9_]*[A-Z_][A-Z0-9_]*$")

func (c *ActivityChangesCmd) fetch(ctx context.Context, client backlog.Client, raw string) (changesResult, error) {
	if c.Init == (c.Cursor != "") {
		return changesResult{}, fmt.Errorf("specify exactly one of --init or --cursor")
	}
	if c.Limit < 1 || c.Limit > 98 {
		return changesResult{}, fmt.Errorf("--limit must be between 1 and 98")
	}
	if !activityProjectKey.MatchString(c.Project) {
		return changesResult{}, fmt.Errorf("--project requires a project key")
	}
	base, err := activityBase(raw)
	if err != nil {
		return changesResult{}, err
	}
	scope := fmt.Sprintf("%x", sha256.Sum256([]byte("activity-v1\n"+base+"\n"+c.Project)))
	cursor := activityCursor{Scope: scope}
	opt := backlog.ListActivitiesOptions{Order: "desc", Count: 1}
	if !c.Init {
		b, err := base64.RawURLEncoding.DecodeString(c.Cursor)
		prev := activityCursor{Last: -1}
		if err != nil || json.Unmarshal(b, &prev) != nil || prev.Scope != scope || prev.Last < 0 {
			return changesResult{}, fmt.Errorf("invalid cursor for this Backlog origin and project")
		}
		cursor = prev
		// Allow for both an inclusive minId and one lookahead within Backlog's 100 row cap.
		opt = backlog.ListActivitiesOptions{Order: "asc", Count: c.Limit + 2, MinId: cursor.Last}
	}
	rows, err := client.ListProjectActivities(ctx, c.Project, opt)
	if err != nil {
		return changesResult{}, err
	}
	result := changesResult{Changes: []issueChange{}}
	groups := map[string]int{}
	consumed := 0
	for i, row := range rows {
		if row.ID <= 0 || int64(int(row.ID)) != row.ID || (!c.Init && ((i > 0 && row.ID < rows[i-1].ID) || row.ID < int64(opt.MinId))) {
			return changesResult{}, fmt.Errorf("invalid or unordered activity ID")
		}
		if row.ID == int64(cursor.Last) {
			continue
		}
		if consumed == c.Limit {
			result.HasMore = true
			break
		}
		cursor.Last = int(row.ID)
		if c.Init {
			break
		}
		consumed++
		if err := result.add(groups, row, c.Project, base); err != nil {
			return changesResult{}, err
		}
	}
	if !c.Init && len(rows) >= opt.Count && !result.HasMore {
		if consumed == 0 {
			return changesResult{}, fmt.Errorf("activity page did not advance")
		}
		result.HasMore = true
	}
	data, err := json.Marshal(cursor)
	if err != nil {
		return changesResult{}, err
	}
	result.NextCursor = base64.RawURLEncoding.EncodeToString(data)
	return result, nil
}

func (r *changesResult) add(groups map[string]int, a domain.Activity, project, base string) error {
	// Only direct issue events carry a reliable single-issue reference.
	if a.Type < 1 || a.Type > 4 {
		return nil
	}
	rawID := fmt.Sprint(a.Content["key_id"])
	if f, ok := a.Content["key_id"].(float64); ok {
		rawID = strconv.FormatFloat(f, 'f', -1, 64)
	}
	n, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || n <= 0 {
		return fmt.Errorf("missing or invalid issue key_id for activity %d", a.ID)
	}
	key := fmt.Sprintf("%s-%d", project, n)
	i, ok := groups[key]
	if !ok {
		i = len(r.Changes)
		groups[key] = i
		r.Changes = append(r.Changes, issueChange{IssueKey: key, URL: base + "/view/" + key, ChangedFields: []string{}})
	}
	item := &r.Changes[i]
	item.ActivityIDs = append(item.ActivityIDs, a.ID)
	comment, _ := a.Content["comment"].(map[string]any)
	body, _ := comment["content"].(string)
	if a.Type == 3 || strings.TrimSpace(body) != "" {
		item.Comments++
	}
	changes, _ := a.Content["changes"].([]any)
	for _, raw := range changes {
		change, _ := raw.(map[string]any)
		field, _ := change["field"].(string)
		if field != "" && !slices.Contains(item.ChangedFields, field) {
			item.ChangedFields = append(item.ChangedFields, field)
		}
	}
	return nil
}
