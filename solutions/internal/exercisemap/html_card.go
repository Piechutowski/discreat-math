package exercisemap

const pageGlue = `
(() => {
  const key = "discreat-math-progress";
  const read = () => {
    let stored = null;
    try { stored = window.localStorage.getItem(key); } catch (error) { stored = null; }
    if (stored !== null) { return stored; }
    const cookie = document.cookie.split("; ").find((part) => part.startsWith(key + "="));
    return cookie ? decodeURIComponent(cookie.slice(key.length + 1)) : null;
  };
  const data = JSON.parse(document.getElementById("exercise-data").textContent);
  const app = Elm.Main.init({ node: document.getElementById("app"), flags: {
    data: data, saved: read(), opening: decodeURIComponent(window.location.hash) } });
  app.ports.progressSave.subscribe((value) => {
    try { window.localStorage.setItem(key, value); } catch (error) { }
    document.cookie = key + "=" + encodeURIComponent(value) + "; max-age=31536000; path=/; SameSite=Lax";
  });
  app.ports.textCopy.subscribe((value) => {
    if (!navigator.clipboard) { app.ports.textCopied.send(false); return; }
    navigator.clipboard.writeText(value).then(
      () => { app.ports.textCopied.send(true); },
      () => { app.ports.textCopied.send(false); });
  });
})();
`
