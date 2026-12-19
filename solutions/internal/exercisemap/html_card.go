package exercisemap

const pageGlue = `
(() => {
  const key = "discreat-math-progress";
  const languageKey = "discreat-math-language";
  const read = (name) => {
    let stored = null;
    try { stored = window.localStorage.getItem(name); } catch (error) { stored = null; }
    if (stored !== null) { return stored; }
    const cookie = document.cookie.split("; ").find((part) => part.startsWith(name + "="));
    return cookie ? decodeURIComponent(cookie.slice(name.length + 1)) : null;
  };
  const write = (name, value) => {
    try { window.localStorage.setItem(name, value); } catch (error) { }
    document.cookie = name + "=" + encodeURIComponent(value) + "; max-age=31536000; path=/; SameSite=Lax";
  };
  const data = JSON.parse(document.getElementById("exercise-data").textContent);
  const app = Elm.Main.init({ node: document.getElementById("app"), flags: {
    data: data, saved: read(key), opening: decodeURIComponent(window.location.hash),
    language: read(languageKey) || "en" } });
  app.ports.progressSave.subscribe((value) => { write(key, value); });
  app.ports.languageSave.subscribe((value) => {
    write(languageKey, value);
    document.documentElement.lang = value;
  });
  app.ports.textCopy.subscribe((value) => {
    if (!navigator.clipboard) { app.ports.textCopied.send(false); return; }
    navigator.clipboard.writeText(value).then(
      () => { app.ports.textCopied.send(true); },
      () => { app.ports.textCopied.send(false); });
  });
})();
`
