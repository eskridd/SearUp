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

// Autocomplete
(function () {
  var q = document.getElementById("q");
  if (!q) return;
  var box = document.createElement("ul");
  box.className = "autocomplete";
  box.style.display = "none";
  q.parentNode.style.position = "relative"; q.parentNode.appendChild(box);
  var t;
  q.addEventListener("input", function () {
    clearTimeout(t);
    var v = q.value.trim();
    if (v.length < 2) { box.style.display = "none"; return; }
    t = setTimeout(function () {
      fetch("/suggest?q=" + encodeURIComponent(v)).then(function (r) { return r.json(); }).then(function (data) {
        var items = (Array.isArray(data) && data[1]) ? data[1] : [];
        box.innerHTML = "";
        items.slice(0, 8).forEach(function (it) {
          var li = document.createElement("li");
          li.textContent = it;
          li.addEventListener("click", function () { q.value = it; box.style.display = "none"; });
          box.appendChild(li);
        });
        box.style.display = items.length ? "block" : "none";
      }).catch(function () { box.style.display = "none"; });
    }, 200);
  });
  document.addEventListener("click", function (e) { if (e.target !== q) box.style.display = "none"; });
})();

