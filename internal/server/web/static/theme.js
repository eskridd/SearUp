(function () {
  var root = document.documentElement;
  var stored = localStorage.getItem("theme") || "auto";
  root.dataset.theme = stored;

  function isDark(t) {
    return t === "dark" || (t === "auto" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  }

  function updateThemeBtn(t) {
    var btn = document.querySelector(".theme-toggle");
    if (!btn) return;
    btn.textContent = isDark(t) ? "Light" : "Dark";
  }

  function toggleTheme() {
    var cur = root.dataset.theme || "auto";
    var next = isDark(cur) ? "light" : "dark";
    root.dataset.theme = next;
    localStorage.setItem("theme", next);
    updateThemeBtn(next);
  }

  function highlightSnippets() {
    var q = document.getElementById("q");
    if (!q || !q.value) return;
    var term = q.value.trim();
    if (!term) return;
    var escaped = term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    var re = new RegExp("(" + escaped + ")", "gi");
    document.querySelectorAll(".result-snippet").forEach(function (el) {
      var text = el.textContent;
      var parts = text.split(re);
      if (parts.length <= 1) return;
      var frag = document.createDocumentFragment();
      parts.forEach(function (part, i) {
        if (!part) return;
        if (i % 2 === 1) {
          var mark = document.createElement("mark");
          mark.textContent = part;
          frag.appendChild(mark);
        } else {
          frag.appendChild(document.createTextNode(part));
        }
      });
      el.textContent = "";
      el.appendChild(frag);
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    updateThemeBtn(root.dataset.theme || "auto");
    var btn = document.querySelector(".theme-toggle");
    if (btn) {
      btn.addEventListener("click", toggleTheme);
    }
    highlightSnippets();
  });
})();

// Keyboard shortcuts
document.addEventListener("keydown", function (e) {
  if (e.target && (e.target.tagName === "INPUT" || e.target.tagName === "TEXTAREA")) return;
  if (e.key === "/") { e.preventDefault(); var q = document.getElementById("q"); if (q) q.focus(); }
  if (e.key === "Escape") { var q = document.getElementById("q"); if (q) { q.value = ""; q.blur(); } }
});
