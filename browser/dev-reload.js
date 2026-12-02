const pendingStylesheets = new WeakMap();
new EventSource("/esbuild").addEventListener("change", (event) => {
  const { added, removed, updated } = JSON.parse(event.data);
  if (added.length || removed.length || updated.some((path) => !path.endsWith(".css"))) {
    location.reload();
    return;
  }

  for (const link of document.querySelectorAll('link[rel="stylesheet"]:not([data-reloading])')) {
    const url = new URL(link.href);
    if (url.origin !== location.origin || !updated.includes(url.pathname)) continue;

    // Keep the old stylesheet active until its replacement finishes loading.
    pendingStylesheets.get(link)?.remove();
    const replacement = link.cloneNode();
    pendingStylesheets.set(link, replacement);
    replacement.dataset.reloading = "";
    url.searchParams.set("reload", performance.now());
    replacement.href = url.href;
    replacement.onload = () => {
      if (pendingStylesheets.get(link) !== replacement) return;
      delete replacement.dataset.reloading;
      link.remove();
    };
    replacement.onerror = () => replacement.remove();
    link.after(replacement);
  }
});
