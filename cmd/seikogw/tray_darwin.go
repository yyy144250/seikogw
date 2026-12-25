//go:build desktop && darwin && cgo

package main

// tray_darwin.go 安装 macOS 菜单栏图标，并管理开机登录项。菜单不改变路由。

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework Cocoa -framework ServiceManagement
#include <stdlib.h>
#import <Cocoa/Cocoa.h>
#import <ServiceManagement/ServiceManagement.h>

// AppKit 必须在主线程使用。菜单只控制窗口与正常退出，不改变路由。
static NSStatusItem *item;
extern void seikoMenuEvent(int);
@interface SGMenu : NSObject<NSMenuDelegate> {
 NSTimer *refresh;
}
@end
@implementation SGMenu
-(void)refreshStatus:(NSTimer *)timer {
 seikoMenuEvent(0);
}
-(void)menuWillOpen:(NSMenu *)menu {
 [menu itemAtIndex:0].title=@"正在读取网关…";
 [menu itemAtIndex:1].title=@"正在读取今日用量…";
 [menu itemAtIndex:2].title=@"正在读取最近调用…";
 seikoMenuEvent(0);
 [refresh invalidate];
 refresh=[NSTimer timerWithTimeInterval:3 target:self selector:@selector(refreshStatus:) userInfo:nil repeats:YES];
 [[NSRunLoop mainRunLoop] addTimer:refresh forMode:NSRunLoopCommonModes];
}
-(void)menuDidClose:(NSMenu *)menu {
 [refresh invalidate];
 refresh=nil;
}
-(void)show:(id)sender {
 [NSApp activateIgnoringOtherApps:YES];
 for(NSWindow *w in [NSApp windows]) if([w canBecomeMainWindow]) {
  [w deminiaturize:nil]; [w makeKeyAndOrderFront:nil];break;
 }
 if ([sender tag]>0) seikoMenuEvent((int)[sender tag]);
}
@end
static SGMenu *actions;
static void installMenu(void){
 dispatch_async(dispatch_get_main_queue(), ^{
  if(item) return;
  actions=[SGMenu new];
  item=[[[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength] retain];
  item.button.title=@"Seiko";
  NSMenu *menu=[[NSMenu alloc] initWithTitle:@"SeikoGW"];
  menu.delegate=actions;
  menu.minimumWidth=320;
  for(NSString *title in @[@"正在读取网关…", @"正在读取今日用量…", @"正在读取最近调用…"])
   [menu addItemWithTitle:title action:NULL keyEquivalent:@""];
  [menu addItem:[NSMenuItem separatorItem]];
  int tag=1;
  for(NSString *title in @[@"实时请求", @"会话", @"环境检查"]) {
   NSMenuItem *link=[menu addItemWithTitle:title action:@selector(show:) keyEquivalent:@""];
   link.target=actions;
   link.tag=tag++;
  }
  [menu addItem:[NSMenuItem separatorItem]];
  [menu addItemWithTitle:@"打开 SeikoGW" action:@selector(show:) keyEquivalent:@""].target=actions;
  [menu addItem:[NSMenuItem separatorItem]];
  [menu addItemWithTitle:@"退出 SeikoGW" action:@selector(terminate:) keyEquivalent:@"q"].target=NSApp;
  item.menu=menu;
 });
}
// Keep the same three native items, including while the menu tracks input.
static void menuText(int index, const char *text){
 @autoreleasepool {
  NSString *value=[[NSString alloc] initWithUTF8String:text];
  CFRunLoopPerformBlock(CFRunLoopGetMain(), kCFRunLoopCommonModes, ^{
    [item.menu itemAtIndex:index].title=value;
  });
  CFRunLoopWakeUp(CFRunLoopGetMain());
  [value release];
 }
}
static int loginState(int setting){
 @autoreleasepool {
  if (@available(macOS 13.0,*)){
    SMAppService *app=[SMAppService mainAppService];
    if(setting>=0){
      NSError *error=nil;
      BOOL ok=setting?[app registerAndReturnError:&error]:[app unregisterAndReturnError:&error];
      if(!ok)return -1;
    }
    return (int)app.status;
  }
  return -1;
 }
}
*/
import "C"
import (
	"context"
	"errors"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/yyy144250/seikogw/internal/store"
)

func trayText(index int, title string) {
	value := C.CString(title)
	defer C.free(unsafe.Pointer(value))
	C.menuText(C.int(index), value)
}

// No background polling while the menu is closed. Navigation is delivered
// independently so a slow disk cannot stall opening the app.
func (d *Desktop) tray(ctx context.Context, shutdown context.Context) {
	C.installMenu()
	go func() {
		for {
			select {
			case <-shutdown.Done():
				return
			case tag := <-menuActions:
				if tag >= 1 && tag <= 3 {
					runtime.EventsEmit(ctx, "tray-open", []string{"live", "sessions", "environment"}[tag-1])
				}
			}
		}
	}()
	go func() {
		var day store.DayMeter
		for {
			select {
			case <-shutdown.Done():
				return
			case <-menuRefresh:
				d.mu.Lock()
				m, running := d.live, d.srv != nil
				d.mu.Unlock()
				trayText(0, menuActivity(running, m.Snapshot()))
				db, err := openStore()
				if err == nil {
					day, err = db.ReadDayMeter(shutdown, day, time.Now())
					db.Close()
				}
				if err != nil {
					trayText(1, "今日用量暂不可用")
					trayText(2, "最近调用暂不可用")
					continue
				}
				usage, last := menuDaily(day)
				trayText(1, usage)
				trayText(2, last)
			}
		}
	}()
}

// Login 查询或修改开机登录项。setting 为负数时只读取当前状态。
func (d *Desktop) Login(setting int) (int, error) {
	status := int(C.loginState(C.int(setting)))
	if status < 0 {
		return status, errors.New("无法管理登录项，请在 macOS 系统设置中检查登录项权限")
	}
	return status, nil
}
