package app

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/baidunetgo/internal/baidu"
	"github.com/pengstem/baidunetgo/internal/fakepan"
)

func TestRestoreLastDir(t *testing.T) {
	t.Setenv("BAIDUNETGO_ROUTE", "")
	t.Setenv("BAIDUNETGO_CAPTURE", "")
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	if err := (settings{Manual: true}).save(); err != nil {
		t.Fatal(err)
	}
	const dir = "/照片/旅行 %20?#"
	srv := fakepan.New()
	t.Cleanup(srv.Close)
	srv.Add(fakepan.Node{Path: dir, IsDir: true})
	srv.Add(fakepan.Node{Path: dir + "/行程.txt", Category: baidu.CategoryDoc})
	client := baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 1}, srv.URL)
	user, err := client.User(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	open := func(t *testing.T, user *baidu.User, text string) (*App, *ui.Tester) {
		t.Helper()
		a := New()
		a.settings = loadSettings()
		a.signedIn(client, user, false)
		t.Cleanup(a.onSignedOut)
		tt := ui.NewTester(a.View, 1180, 760)
		tt.SetLocale("zh-Hans")
		waitFor(t, tt, text)
		return a, tt
	}
	toggle := func(t *testing.T, a *App, tt *ui.Tester) {
		t.Helper()
		a.router.Push("/settings")
		waitFor(t, tt, "启动时恢复上次打开的文件夹")
		tt.Advance(time.Second)
		sw, ok := tt.AccessByRole(ui.RoleSwitch, "启动时恢复上次打开的文件夹")
		if !ok || sw.Offscreen {
			t.Fatal("startup directory switch is missing")
		}
		r := sw.Bounds
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	t.Run("keep the last browsed folder on quit", func(t *testing.T) {
		a, tt := open(t, user, "安装包.dmg")
		if a.settings.RestoreLastDir {
			t.Fatal("restoring the last folder should be off by default")
		}
		a.router.Push(filesRoute(dir))
		waitFor(t, tt, "行程.txt")
		toggle(t, a, tt)
		a.Shutdown()
		a.xfer = nil // Shutdown already closed the transfer manager.
		saved := loadSettings()
		if !saved.RestoreLastDir || saved.LastDir == nil || saved.LastDir.Path != dir || saved.LastDir.UK != user.UK {
			t.Fatalf("saved settings: %+v, last directory: %+v", saved, saved.LastDir)
		}
	})
	t.Run("restore for the same account", func(t *testing.T) {
		a, _ := open(t, user, "行程.txt")
		if a.currentDir() != dir || a.router.CanGoBack() {
			t.Fatalf("startup directory %q, can go back %t", a.currentDir(), a.router.CanGoBack())
		}
	})
	t.Run("start at root for another account", func(t *testing.T) {
		other := *user
		other.UK++
		a, _ := open(t, &other, "安装包.dmg")
		if a.currentDir() != "/" {
			t.Fatalf("startup directory %q", a.currentDir())
		}
	})
	t.Run("fall back if the saved folder is missing", func(t *testing.T) {
		s := loadSettings()
		s.LastDir.Path = "/已删除的文件夹"
		if err := s.save(); err != nil {
			t.Fatal(err)
		}
		a, _ := open(t, user, "安装包.dmg")
		if a.currentDir() != "/" || a.router.CanGoBack() {
			t.Fatalf("startup directory %q, can go back %t", a.currentDir(), a.router.CanGoBack())
		}
	})
	t.Run("disable restoration", func(t *testing.T) {
		a, tt := open(t, user, "安装包.dmg")
		toggle(t, a, tt)
		if s := loadSettings(); s.RestoreLastDir || s.LastDir != nil {
			t.Fatalf("saved settings: %+v", s)
		}
	})
}
