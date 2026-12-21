// Tema: ikuti perangkat; pilihan manual disimpan. Dimuat di <head> agar tidak berkedip.
(function () {
  var d = document.documentElement, KEY = "say_theme", mq = matchMedia("(prefers-color-scheme: dark)");
  function stored() { try { return localStorage.getItem(KEY); } catch (e) { return null; } }
  function apply() { var s = stored(); d.dataset.theme = s === "light" || s === "dark" ? s : mq.matches ? "dark" : "light"; chrome(); }
  // Warna bilah browser mengikuti tema aktif (pilihan manual menimpa media query).
  function chrome() {
    var c = getComputedStyle(d).getPropertyValue("--chrome").trim();
    if (!c) return;
    document.querySelectorAll('meta[name="theme-color"]').forEach(function (m, i) { if (i) m.remove(); else { m.removeAttribute("media"); m.content = c; } });
  }
  d.classList.add("js");
  apply();
  mq.addEventListener("change", apply);
  document.addEventListener("DOMContentLoaded", function () {
    var b = document.getElementById("theme-btn");
    if (!b) return;
    b.hidden = false;
    b.addEventListener("click", function () {
      var next = d.dataset.theme === "dark" ? "light" : "dark";
      try { localStorage.setItem(KEY, next); } catch (e) {}
      apply();
    });
  });
})();
