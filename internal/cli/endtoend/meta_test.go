package endtoend

import (
	"encoding/json/jsontext"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/kata/internal/cli/clitest"
	"go.kenn.io/kata/internal/cli/realdaemon"
	"go.kenn.io/kata/internal/testenv"
)

func TestMetaSetStoresJSONStringAndGetReturnsValue(t *testing.T) {
	env, dir, pid := realdaemon.SetupCLIWorkspace(t)
	ref := realdaemon.CreateIssue(t, env, pid, "metadata string issue")

	out := realdaemon.RunCLI(t, env, dir, "meta", "set", ref, "work.attention", "needs-human")
	assert.Contains(t, out, "set")
	assert.Contains(t, out, ref)
	assert.Contains(t, out, "work.attention")
	assert.Contains(t, out, "rev-2")

	issue := fetchMetaIssueViaHTTP(t, env, pid, ref)
	require.JSONEq(t, `{"work.attention":"needs-human"}`, string(issue.Issue.Metadata))

	getOut := realdaemon.RunCLI(t, env, dir, "meta", "get", ref, "work.attention")
	assert.Equal(t, "needs-human", getOut)
}

func TestMetaSetChangesSeveralKeysTogether(t *testing.T) {
	env, dir, pid := realdaemon.SetupCLIWorkspace(t)
	ref := realdaemon.CreateIssue(t, env, pid, "several metadata keys")
	realdaemon.RunCLI(t, env, dir, "meta", "set", ref, "work.pr_state", "merged")

	realdaemon.RunCLI(t, env, dir, "meta", "set", ref, "--if-match", "2",
		"--meta", "work.pr_url=https://example.com/pull/2", "--meta", "work.attention=ok", "--unset", "work.pr_state")
	issue := fetchMetaIssueViaHTTP(t, env, pid, ref)
	require.JSONEq(t, `{"work.pr_url":"https://example.com/pull/2","work.attention":"ok"}`, string(issue.Issue.Metadata))
	assert.Equal(t, int64(3), issue.Issue.Revision, "one write makes one revision")

	_, err := realdaemon.RunCLICapture(t, env, dir, "meta", "set", ref, "--meta", "work.note=x", "--meta", "work.attention=busy")
	require.Error(t, err)
	after := fetchMetaIssueViaHTTP(t, env, pid, ref)
	assert.JSONEq(t, string(issue.Issue.Metadata), string(after.Issue.Metadata), "a refused key keeps the others out")
}

type metaIssueResponse struct {
	Issue struct {
		ShortID  string         `json:"short_id"`
		Metadata jsontext.Value `json:"metadata"`
		Revision int64          `json:"revision"`
	} `json:"issue"`
}

func fetchMetaIssueViaHTTP(t *testing.T, env *testenv.Env, pid int64, ref string) metaIssueResponse {
	t.Helper()
	issue := clitest.GetJSON[metaIssueResponse](t, env.URL+"/api/v1/projects/"+clitest.Itoa(pid)+"/issues/"+ref)
	if len(strings.TrimSpace(string(issue.Issue.Metadata))) == 0 {
		issue.Issue.Metadata = jsontext.Value(`{}`)
	}
	return issue
}
