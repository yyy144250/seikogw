//go:build desktop && darwin && cgo

package main

// tray_darwin.go 安装 macOS 菜单栏图标，并管理开机登录项。菜单不改变路由。

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework Cocoa -framework ServiceManagement
#import <Cocoa/Cocoa.h>
#import <ServiceManagement/ServiceManagement.h>

// AppKit 必须在主线程使用。菜单只控制窗口与正常退出，不改变路由。
static NSStatusItem *item;
@interface SGMenu : NSObject
@end
@implementation SGMenu
-(void)show:(id)sender {
 [NSApp activateIgnoringOtherApps:YES];
 for(NSWindow *w in [NSApp windows]) if([w canBecomeMainWindow]) {
  [w deminiaturize:nil]; [w makeKeyAndOrderFront:nil];break;
 }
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
  [menu addItemWithTitle:@"打开 SeikoGW" action:@selector(show:) keyEquivalent:@""].target=actions;
  [menu addItem:[NSMenuItem separatorItem]];
  [menu addItemWithTitle:@"退出 SeikoGW" action:@selector(terminate:) keyEquivalent:@"q"].target=NSApp;
  item.menu=menu;
 });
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
)

func tray(context.Context) { C.installMenu() }

// Login 查询或修改开机登录项。setting 为负数时只读取当前状态。
func (d *Desktop) Login(setting int) (int, error) {
	status := int(C.loginState(C.int(setting)))
	if status < 0 {
		return status, errors.New("无法管理登录项，请在 macOS 系统设置中检查登录项权限")
	}
	return status, nil
}
