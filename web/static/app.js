(function () {
  // Pilihan bahasa diingat hanya untuk mengarahkan kunjungan berikutnya dari "/" (SOT 5a).
  var KEY = "say_lang";
  try {
    document.querySelectorAll("[data-lang]").forEach(function (a) {
      a.addEventListener("click", function () { localStorage.setItem(KEY, a.dataset.lang); });
    });
    if (location.pathname === "/" && localStorage.getItem(KEY) === "en") location.replace("/en/" + location.hash);
  } catch (e) {}

  // Zoom cubit dilarang di HP (iOS mengabaikan user-scalable=no).
  document.addEventListener("gesturestart", function (e) { e.preventDefault(); });

  // Kartu muncul saat masuk layar; tanpa IntersectionObserver semuanya langsung tampil.
  var cards = document.querySelectorAll(".card");
  if ("IntersectionObserver" in window) {
    var ci = new IntersectionObserver(function (es) {
      es.forEach(function (e) { if (e.isIntersecting) { e.target.classList.add("in"); ci.unobserve(e.target); } });
    }, { rootMargin: "0px 0px -8% 0px" });
    cards.forEach(function (c) { ci.observe(c); });
  } else cards.forEach(function (c) { c.classList.add("in"); });
  // Pengaman: kartu tidak pernah tertinggal tersembunyi (mis. loncat lewat tautan atau tab di latar).
  setTimeout(function () { cards.forEach(function (c) { c.classList.add("in"); }); }, 2500);

  // Dock/nav atas: tandai tujuan yang sedang terlihat (hero, menu, kontak).
  var navs = Array.from(document.querySelectorAll(".nav-d a"));
  var secs = ["top", "menu", "kontak"].map(function (id) { return document.getElementById(id); }).filter(Boolean);
  function navMark(id) {
    navs.forEach(function (a) { var t = a.dataset.nav || a.getAttribute("href").slice(1); if (t === id) a.setAttribute("aria-current", "true"); else a.removeAttribute("aria-current"); });
  }
  function navScan() {
    var y = window.scrollY + window.innerHeight * 0.4, cur = "top";
    secs.forEach(function (s) { if (s.offsetTop <= y) cur = s.id; });
    if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4) cur = "kontak";
    navMark(cur);
  }
  addEventListener("scroll", navScan, { passive: true });
  navScan();

  // Chip kategori mengikuti bagian yang sedang terlihat; tidak ada yang aktif sebelum menu dimulai.
  var chips = Array.from(document.querySelectorAll(".chips a")), dockA = Array.from(document.querySelectorAll(".dock a"));
  var sections = Array.from(document.querySelectorAll("main section[id]"));
  if (!chips.length) return;
  var lastChip = null;
  function chipScan() {
    var y = window.scrollY + 160, cur = null;
    sections.forEach(function (s) { if (s.offsetTop <= y) cur = s.id; });
    if (cur === lastChip) return;
    lastChip = cur;
    if (!cur) { var bx = chips[0].closest(".container"); if (bx) bx.scrollLeft = 0; }
    dockA.forEach(function (a) { if (a.getAttribute("href").slice(1) === cur) a.setAttribute("aria-current", "true"); else a.removeAttribute("aria-current"); });
    chips.forEach(function (a) {
      var on = a.getAttribute("href").slice(1) === cur;
      if (on) {
        a.setAttribute("aria-current", "true");
        var box = a.closest(".container");
        if (box && box.scrollWidth > box.clientWidth) box.scrollLeft = a.offsetLeft - (box.clientWidth - a.offsetWidth) / 2;
      } else a.removeAttribute("aria-current");
    });
  }
  addEventListener("scroll", chipScan, { passive: true });
  chipScan();
})();
