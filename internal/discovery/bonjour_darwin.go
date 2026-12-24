//go:build darwin && cgo

package discovery

/*
#include <dns_sd.h>
#include <arpa/inet.h>
#include <poll.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#define SERVICE "_seikogw._tcp"
typedef struct { int state; char names[64][32]; uint32_t interfaces[64]; } results;
static void registered(DNSServiceRef s,DNSServiceFlags flags,DNSServiceErrorType err,const char *name,const char *type,const char *domain,void *ctx){
 ((results*)ctx)->state=err?-1:1;
}
static void found(DNSServiceRef s,DNSServiceFlags flags,uint32_t idx,DNSServiceErrorType err,const char *name,const char *type,const char *domain,void *ctx){
 results *r=ctx;
 if(err){r->state=-1;return;}
 if(!name || strlen(name)!=20 || strncmp(name,"SeikoGW-",8))return;
 int freeIndex=-1;
 for(int i=0;i<64;i++){
   if(!r->names[i][0])freeIndex=i;
   if(r->interfaces[i]==idx&&!strcmp(r->names[i],name)){
     if(!(flags&kDNSServiceFlagsAdd))r->names[i][0]=0;
     return;
   }
 }
 if((flags&kDNSServiceFlagsAdd)&&freeIndex>=0){
   r->interfaces[freeIndex]=idx;
   memcpy(r->names[freeIndex],name,21);
 }
}
static int collect(DNSServiceRef ref, results *r){
 struct pollfd p={DNSServiceRefSockFD(ref),POLLIN,0};
 if(p.fd<0)return -1;
 uint64_t start=clock_gettime_nsec_np(CLOCK_MONOTONIC_RAW);
 while(!r->state){
   int elapsed=(int)((clock_gettime_nsec_np(CLOCK_MONOTONIC_RAW)-start)/1000000);
   if(elapsed>=2300)break;
   int n=poll(&p,1,2300-elapsed);
   if(n==0)break;
   if(n<0||!(p.revents&POLLIN)||DNSServiceProcessResult(ref))return -1;
 }
 return r->state;
}
static DNSServiceRef publish(uint32_t idx,uint16_t port,const char *name,results *r){
 DNSServiceRef ref;
 if(DNSServiceRegister(&ref,kDNSServiceFlagsNoAutoRename,idx,name,SERVICE,"local.",NULL,htons(port),0,NULL,registered,r))return NULL;
 if(collect(ref,r)!=1){DNSServiceRefDeallocate(ref);return NULL;}
 return ref;
}
static int discover(uint32_t idx, results *r){
 DNSServiceRef ref;
 if(DNSServiceBrowse(&ref,0,idx,SERVICE,"local.",found,r))return -1;
 int state=collect(ref,r);
 DNSServiceRefDeallocate(ref);
 return state;
}
*/
import "C"
import (
	"sync"
	"unsafe"
)

func register(idx uint32, port uint16, id string) (func(), error) {
	name := C.CString("SeikoGW-" + id)
	defer C.free(unsafe.Pointer(name))
	r := (*C.results)(C.calloc(1, C.sizeof_results))
	ref := C.publish(C.uint32_t(idx), C.uint16_t(port), name, r)
	if ref == nil {
		C.free(unsafe.Pointer(r))
		return nil, unavailable
	}
	return sync.OnceFunc(func() { C.DNSServiceRefDeallocate(ref); C.free(unsafe.Pointer(r)) }), nil
}
func browse(idx uint32) ([]string, error) {
	var r C.results
	if C.discover(C.uint32_t(idx), &r) < 0 {
		return nil, unavailable
	}
	var names []string
	for i := range r.names {
		if r.names[i][0] != 0 {
			names = append(names, C.GoString(&r.names[i][0]))
		}
	}
	return names, nil
}
