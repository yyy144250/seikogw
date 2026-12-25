// The sole native channel is installed on this isolated page only.
((bundle) => {
  const {port1, port2} = new MessageChannel();
  const theme = matchMedia("(prefers-color-scheme: dark)");
  const appearance = () => theme.matches ? "dark" : "light";
  const style = document.createElement("style");
  style.textContent = bundle.CSS;
  document.head.append(style);
  const script = document.createElement("script");
  script.type = "module";
  script.nonce = document.currentScript.nonce;
  script.textContent = bundle.JS;
  const report = () => {
    const el = document.getElementById("root");
    if (el) {
      el.textContent = "扩展未能启动。请检查构建产物和 SDK 版本，重新加载后再试。";
      el.style.padding = "24px";
    }
  };
  script.onerror = report;
  let started = false;
  const timer = setTimeout(() => { if (!started) report() }, 8000);
  window.addEventListener("error", () => { if (!started) report() });
  port1.onmessage = ({data}) => {
    if (data?.type === "ready" && data.v === 1) {
      started = true;
      clearTimeout(timer);
      return;
    }
    if (!started) return;
    try {
      const raw = JSON.stringify(data);
      if (raw.length <= 4096) window.webkit.messageHandlers.seiko.postMessage(raw);
    } catch {}
  };
  window.seikoDeliver = message => port1.postMessage(message);
  theme.addEventListener("change", () => port1.postMessage({type:"theme",theme:appearance()}));
  window.addEventListener("pagehide", () => {port1.postMessage({type:"close"});port1.close()},{once:true});
  script.onload = () => window.postMessage({
    type:"seiko.init", v:1, theme:appearance(),
    host:{name:"SeikoGW",apiVersion:1,version:bundle.HostVersion},
    extension:{name:bundle.Name,id:bundle.ID,version:bundle.Version,permissions:bundle.Permissions || []}
  }, "*", [port2]);
  document.body.append(script);
})(__BUNDLE__);
