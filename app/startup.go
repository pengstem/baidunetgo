package app

import (
	"cmp"
	"errors"
	"log"
	"os"

	"github.com/pengstem/baidunetgo/internal/baidu"
)

// restoreLastDir opens the saved directory once its account is signed in.
func (a *App) restoreLastDir() {
	saved := a.settings.LastDir
	if !a.settings.RestoreLastDir || saved == nil || saved.UK == 0 || saved.UK != a.sess.user.UK ||
		a.fake || os.Getenv("BAIDUNETGO_ROUTE") != "" {
		return
	}
	if route := filesRoute(saved.Path); route != "/files" {
		a.restoringDir = saved.Path
		a.router.Replace(route)
	}
}

// finishDirRestore returns to the root if the startup directory vanished.
// Other errors are shown by the browser, which can retry the listing.
func (a *App) finishDirRestore(err error) {
	dir := a.restoringDir
	a.restoringDir = ""
	var apiErr *baidu.APIError
	if !errors.As(err, &apiErr) || (apiErr.Errno != -9 && apiErr.Errno != 31066) {
		return
	}
	if a.lastDir == dir {
		a.lastDir = "/"
	}
	if a.currentDir() == dir {
		a.router.Replace("/files")
		a.toast("上次打开的文件夹已不存在，已返回网盘根目录", "")
	}
}

// saveLastDir remembers the folder shown at quit, or the last one seen
// before leaving the browser.
func (a *App) saveLastDir() {
	if !a.settings.RestoreLastDir || a.sess.user == nil || a.sess.user.UK == 0 ||
		a.fake || os.Getenv("BAIDUNETGO_ROUTE") != "" || os.Getenv("BAIDUNETGO_CAPTURE") != "" {
		return
	}
	dir := cmp.Or(a.currentDir(), a.lastDir)
	if dir == "" {
		return
	}
	a.settings.LastDir = &savedDirectory{UK: a.sess.user.UK, Path: dir}
	if err := a.settings.save(); err != nil {
		log.Printf("settings: save last directory: %v", err)
	}
}
