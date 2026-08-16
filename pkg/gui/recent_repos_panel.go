package gui

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/jesseduffield/lazygit/pkg/env"
)

// updateRecentRepoList registers the fact that we opened lazygit in this repo,
// so that we can open the same repo via the 'recent repos' menu
func (gui *Gui) updateRecentRepoList() error {
	appState := gui.c.GetAppState()

	currentRepo, err := os.Getwd()
	if err != nil {
		return err
	}

	// The env vars with which git finds a repo whose git dir isn't at
	// <path>/.git; remembered so that the menu can come back to such a repo.
	// Taken from the repo paths rather than from the process env, so they also
	// cover a repo whose location lazygit worked out itself (core.worktree).
	locationEnvVars := gui.git.RepoPaths.GitLocationEnvVars()

	if gui.git.Status.IsBareRepo() && len(locationEnvVars) == 0 {
		// a bare repo without a work tree has no directory to come back to
		gui.c.Log.Info("Not appending bare repo to recent repo list")
		return nil
	}

	if len(locationEnvVars) > 0 {
		if appState.RecentRepoGitLocations == nil {
			appState.RecentRepoGitLocations = map[string][]string{}
		}
		appState.RecentRepoGitLocations[currentRepo] = locationEnvVars
	} else {
		delete(appState.RecentRepoGitLocations, currentRepo)
	}

	// TODO: migrate this file to use forward slashes on all OSes for consistency
	// (windows uses backslashes at the moment)
	appState.RecentRepos = newRecentReposList(appState.RecentRepos, currentRepo, appState.RecentRepoGitLocations)

	// drop the locations of repos that fell out of the list
	for path := range appState.RecentRepoGitLocations {
		if !slices.Contains(appState.RecentRepos, path) {
			delete(appState.RecentRepoGitLocations, path)
		}
	}

	return gui.c.SaveAppState()
}

// newRecentReposList returns a new repo list with a new entry but only when it doesn't exist yet
func newRecentReposList(recentRepos []string, currentRepo string, gitLocations map[string][]string) []string {
	newRepos := []string{currentRepo}
	for _, repo := range recentRepos {
		if repo != currentRepo && recentRepoStillExists(repo, gitLocations[repo]) {
			newRepos = append(newRepos, repo)
		}
	}
	return newRepos
}

// recentRepoStillExists reports whether we could still switch to the repo:
// through its recorded git dir if its location was recorded, through
// <path>/.git otherwise.
func recentRepoStillExists(repo string, locationEnvVars []string) bool {
	if gitDir, ok := env.GitDirFromEnvVars(locationEnvVars); ok {
		_, err := os.Stat(gitDir)
		return err == nil
	}
	_, err := os.Stat(filepath.Join(repo, ".git"))
	return err == nil
}
