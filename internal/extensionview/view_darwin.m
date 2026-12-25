//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
extern void sgExtensionEvent(unsigned long long, char *);

// No Wails user scripts, protocol handlers, preferences or persistent data store.
// One native channel per window. The view never gets its registry token.
@interface SGExtension : NSObject<WKNavigationDelegate, WKScriptMessageHandler, NSWindowDelegate>
@property(nonatomic,strong) NSPanel *panel;
@property(nonatomic,strong) WKWebView *web;
@property(nonatomic) unsigned long long serial;
@property(nonatomic) BOOL loading;
@end
static NSMutableDictionary<NSNumber*,SGExtension*> *activeViews;
@implementation SGExtension
-(void)webView:(WKWebView*)web decidePolicyForNavigationAction:(WKNavigationAction*)action decisionHandler:(void (^)(WKNavigationActionPolicy))decision {
 BOOL ok=self.loading && action.targetFrame.isMainFrame &&
  [action.request.URL.absoluteString isEqualToString:@"about:blank"];
 self.loading=NO;
 decision(ok ? WKNavigationActionPolicyAllow : WKNavigationActionPolicyCancel);
}
-(void)webViewWebContentProcessDidTerminate:(WKWebView*)web { [self.panel close]; }
-(void)userContentController:(WKUserContentController*)c didReceiveScriptMessage:(WKScriptMessage*)msg {
 if(msg.webView!=self.web || !msg.frameInfo.isMainFrame || ![msg.body isKindOfClass:[NSString class]])return;
 NSString *s=msg.body;
 if(s.length>0 && s.length<=4096 && [s lengthOfBytesUsingEncoding:NSUTF8StringEncoding]<=4096)
  sgExtensionEvent(self.serial,(char*)s.UTF8String);
}
-(void)windowWillClose:(NSNotification*)n {
 [self.web.configuration.userContentController removeScriptMessageHandlerForName:@"seiko"];
 [self.web stopLoading];
 self.web.navigationDelegate=nil;
 self.panel.delegate=nil;
 self.panel.contentView=nil;
 self.web=nil;
 sgExtensionEvent(self.serial,NULL);
 [activeViews removeObjectForKey:@(self.serial)];
}
@end
void sgShow(unsigned long long key,const char *title,const char *html){
 @autoreleasepool {
 NSString *caption=[NSString stringWithUTF8String:title];
 NSString *doc=[NSString stringWithUTF8String:html];
 dispatch_async(dispatch_get_main_queue(),^{
  if(!activeViews)activeViews=[NSMutableDictionary dictionary];
  SGExtension *ext=[SGExtension new];
  ext.serial=key;
  activeViews[@(key)]=ext;
  WKWebViewConfiguration *config=[WKWebViewConfiguration new];
  config.websiteDataStore=[WKWebsiteDataStore nonPersistentDataStore];
  config.processPool=[WKProcessPool new];
  config.preferences.javaScriptCanOpenWindowsAutomatically=NO;
  [config.userContentController addScriptMessageHandler:ext name:@"seiko"];
  NSRect frame=NSMakeRect(0,0,820,610);
  ext.panel=[[NSPanel alloc] initWithContentRect:frame styleMask:NSWindowStyleMaskTitled|NSWindowStyleMaskClosable|NSWindowStyleMaskResizable backing:NSBackingStoreBuffered defer:NO];
  ext.panel.releasedWhenClosed=NO;
  ext.panel.hidesOnDeactivate=NO;
  ext.panel.minSize=NSMakeSize(420,390);
  ext.panel.title=caption;
  ext.panel.delegate=ext;
  ext.web=[[WKWebView alloc] initWithFrame:frame configuration:config];
  ext.web.navigationDelegate=ext;
  ext.panel.contentView=ext.web;
  [ext.panel center];
  [ext.panel makeKeyAndOrderFront:nil];
  ext.loading=YES;
  [ext.web loadHTMLString:doc baseURL:nil];
 });
 }
}
void sgClose(unsigned long long key){
 dispatch_async(dispatch_get_main_queue(),^{[activeViews[@(key)].panel close];});
}
void sgReply(unsigned long long key,const char *json){
 @autoreleasepool{
 NSString *s=[NSString stringWithUTF8String:json];
 dispatch_async(dispatch_get_main_queue(),^{
  WKWebView *web=activeViews[@(key)].web;
  [web evaluateJavaScript:[NSString stringWithFormat:@"window.seikoDeliver(%@)",s] completionHandler:nil];
 });
 }
}
