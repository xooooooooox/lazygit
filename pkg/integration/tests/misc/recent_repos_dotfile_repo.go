package misc

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// Leaving a dotfile-style repo (one git can only find because we were told
// where it is with --git-dir/--work-tree) and coming back to it through the
// recent repositories menu. The list has to remember that location along with
// the path: nothing at the work tree's path leads to the git dir.

var RecentReposDotfileRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Switch from a dotfile bare repo to a normal repo and back via the recent repos menu",
	ExtraCmdArgs: []string{"--git-dir={{.actualPath}}/.bare", "--work-tree={{.actualPath}}/repo"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		otherRepo, _ := filepath.Abs("../other")
		config.GetAppState().RecentRepos = []string{otherRepo}
	},
	SetupRepo: func(shell *Shell) {
		// we're going to have a directory structure like this:
		// project
		//  - .bare (the git dir)
		//  - repo (the work tree, with no .git of its own)
		//  - other (a normal repo to switch to)
		shell.EmptyCommit("initial commit")
		shell.CloneNonBare("other")

		// now turn the test repo into a dotfile-style bare repo
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "init", "--bare", "../.bare"})
		gitInBareRepo := []string{"git", "--git-dir=../.bare", "--work-tree=."}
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
