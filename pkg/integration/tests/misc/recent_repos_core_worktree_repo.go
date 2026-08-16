package misc

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// The same round trip as recent_repos_dotfile_repo.go, for the other flavour
// of split repo: no --work-tree, the git dir finds its work tree through
// core.worktree, so $GIT_DIR alone is what the recent repos list has to
// remember.

var RecentReposCoreWorktreeRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Switch from a core.worktree repo to a normal repo and back via the recent repos menu",
	ExtraCmdArgs: []string{"--git-dir={{.actualPath}}/.bare"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		otherRepo, _ := filepath.Abs("../other")
		config.GetAppState().RecentRepos = []string{otherRepo}
	},
	SetupRepo: func(shell *Shell) {
		// we're going to have a directory structure like this:
		// project
		//  - .bare (the git dir, finding its work tree via core.worktree)
		//  - repo (the work tree, with no .git of its own)
		//  - other (a normal repo to switch to)
		shell.EmptyCommit("initial commit")
		shell.CloneNonBare("other")

		// turn the test repo into a vcsh-style repo: a "fake bare" git dir
		// that identifies its own work tree through core.worktree
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "--git-dir=../.bare", "init"})
		shell.RunCommand([]string{"git", "--git-dir=../.bare", "config", "core.bare", "false"})
		shell.RunCommand([]string{"git", "--git-dir=../.bare", "config", "core.worktree", "../repo"})
		gitInBareRepo := []string{"git", "--git-dir=../.bare"}
		shell.RunCommand(append(gitInBareRepo, "checkout", "-b", "mybranch"))
		shell.CreateFile("blah", "blah\n")
		shell.RunCommand(append(gitInBareRepo, "add", "blah"))
		shell.RunCommand(append(gitInBareRepo, "commit", "-m", "dotfiles commit"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		assertInDotfilesRepo := func() {
			t.Views().Status().Content(Contains("repo"))
			t.Views().Commits().Lines(
				Contains("dotfiles commit"),
			)
		}

		assertInDotfilesRepo()

		t.GlobalPress(keys.Universal.OpenRecentRepos)
		t.ExpectPopup().Menu().Title(Equals("Recent repositories")).
			Lines(
				Contains("other").IsSelected(),
				Contains("Cancel"),
			).Confirm()

		t.Views().Status().Content(Contains("other"))

		t.GlobalPress(keys.Universal.OpenRecentRepos)
		t.ExpectPopup().Menu().Title(Equals("Recent repositories")).
			Lines(
				Contains("repo").Contains("mybranch").IsSelected(),
				Contains("Cancel"),
			).Confirm()

		assertInDotfilesRepo()
	},
})
