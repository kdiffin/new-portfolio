(function () {
  var root = document.querySelector("[data-reactions]");
  if (!root) return;

  var path = root.dataset.path;
  var key = "reaction:" + path;
  var buttons = root.querySelectorAll("[data-reaction]");

  function readSaved() {
    try {
      return localStorage.getItem(key) || "";
    } catch (_) {
      return "";
    }
  }

  function writeSaved(value) {
    try {
      if (value) localStorage.setItem(key, value);
      else localStorage.removeItem(key);
    } catch (_) {}
  }

  function renderActive(active) {
    buttons.forEach(function (btn) {
      var pressed = btn.dataset.reaction === active;
      btn.setAttribute("aria-pressed", pressed ? "true" : "false");
      var svg = btn.querySelector("svg");
      if (svg) svg.setAttribute("fill", pressed ? "currentColor" : "none");
    });
  }

  var current = readSaved();
  renderActive(current);

  buttons.forEach(function (btn) {
    btn.addEventListener("click", function () {
      var kind = btn.dataset.reaction;
      var prev = current;
      var next = prev === kind ? "" : kind;

      fetch("/react", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: new URLSearchParams({ path: path, kind: next, prev: prev }),
      })
        .then(function (res) {
          if (!res.ok) return null;
          return res.json();
        })
        .then(function (data) {
          if (!data) return;
          var likeEl = root.querySelector('[data-count="like"]');
          var dislikeEl = root.querySelector('[data-count="dislike"]');
          if (likeEl) likeEl.textContent = data.likes;
          if (dislikeEl) dislikeEl.textContent = data.dislikes;
          current = next;
          writeSaved(next);
          renderActive(next);
        });
    });
  });
})();
