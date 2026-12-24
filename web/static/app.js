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

  // Popup kontak dan GoFood: tanpa JS, tautan tel:/GoFood tetap jalan biasa.
  function popup(id, sel, when) {
    var dlg = document.getElementById(id), trig = null;
    if (!dlg || !dlg.showModal) return;
    var cp = dlg.querySelector("[data-copy]"), st = dlg.querySelector("[role=status]"), lbl = cp.querySelector("span"), orig = lbl.textContent, tm;
    document.querySelectorAll(sel).forEach(function (a) {
      a.addEventListener("click", function (e) { if (!when()) return; e.preventDefault(); trig = a; dlg.showModal(); });
    });
    dlg.addEventListener("click", function (e) { if (e.target === dlg || e.target.closest("[data-close]")) dlg.close(); });
    dlg.addEventListener("close", function () { clearTimeout(tm); lbl.textContent = orig; st.textContent = ""; if (trig) trig.focus(); });
    cp.addEventListener("click", function () {
      var t = cp.dataset.copy, ok = function () {
        lbl.textContent = cp.dataset.done; st.textContent = cp.dataset.done;
        clearTimeout(tm); tm = setTimeout(function () { lbl.textContent = orig; st.textContent = ""; }, 2000);
      };
      var fb = function () {
        var x = document.createElement("textarea"); x.value = t; x.style.position = "fixed"; x.style.opacity = "0"; dlg.appendChild(x); x.select();
        try { if (document.execCommand("copy")) ok(); } catch (e) {} x.remove(); cp.focus();
      };
      if (navigator.clipboard && navigator.clipboard.writeText) navigator.clipboard.writeText(t).then(ok, fb); else fb();
    });
  }
  popup("contact-dlg", "a[data-contact]", function () { return true; });
  // Link GoFood membuka aplikasi Gojek di HP; di desktop sering kosong, jadi tawarkan pilihan dulu.
  popup("gofood-dlg", "a[data-gofood]", function () { return matchMedia("(hover: hover) and (pointer: fine)").matches; });

  // Kartu muncul saat masuk layar; tanpa IntersectionObserver semuanya langsung tampil.
  var cards = document.querySelectorAll(".card");
  function clearDelay(e) { if (e.target === this) { this.style.transitionDelay = ""; this.removeEventListener("transitionend", clearDelay); } }
  if ("IntersectionObserver" in window) {
    var ci = new IntersectionObserver(function (es) {
      // Kartu yang masuk bersamaan muncul bergantian 40 ms (maks 120 ms); jeda dihapus setelahnya agar hover/tekan tidak tertunda.
      var n = 0;
      es.forEach(function (e) {
        if (!e.isIntersecting) return;
        var c = e.target;
        c.style.transitionDelay = Math.min(n++, 3) * 40 + "ms";
        c.addEventListener("transitionend", clearDelay);
        c.classList.add("in"); ci.unobserve(c);
      });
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
  var lastChip, lastDock, foot = document.getElementById("kontak");

  // Satu penanda yang bergeser ke item aktif (transform saja); tanpa JS, ::before per item yang tampil.
  function slider(box, items) {
    if (!box) return function () {};
    var ind = document.createElement("i"), shown = false;
    ind.className = "ind jump"; ind.setAttribute("aria-hidden", "true");
    box.appendChild(ind); box.classList.add("has-ind");
    return function () {
      var a = items.filter(function (x) { return x.hasAttribute("aria-current"); })[0];
      if (!a || !box.offsetWidth) { ind.style.opacity = "0"; shown = false; return; }
      var b = box.getBoundingClientRect(), r = a.getBoundingClientRect();
      if (!shown) ind.classList.add("jump"); // dari tersembunyi: langsung di tempat, hanya memudar masuk
      ind.style.width = r.width + "px"; ind.style.height = r.height + "px";
      ind.style.transform = "translate(" + (r.left - b.left + box.scrollLeft) + "px," + (r.top - b.top + box.scrollTop) + "px)";
      ind.style.opacity = "1";
      if (!shown) { ind.offsetWidth; ind.classList.remove("jump"); shown = true; }
    };
  }
  var chipInd = slider(document.querySelector(".chips"), chips), dockInd = slider(document.querySelector(".dock"), dockA);
  addEventListener("resize", function () { chipInd(); dockInd(); });
  function chipScan() {
    var y = window.scrollY + 160, cur = null;
    sections.forEach(function (s) { if (s.offsetTop <= y) cur = s.id; });
    // Dock: kontak aktif begitu footer menempati separuh bawah layar atau halaman mentok bawah.
    var dk = foot && (foot.getBoundingClientRect().top < window.innerHeight * 0.5 || window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4) ? "kontak" : cur;
    if (dk !== lastDock) {
      lastDock = dk;
      dockA.forEach(function (a) { if (a.getAttribute("href").slice(1) === dk) a.setAttribute("aria-current", "true"); else a.removeAttribute("aria-current"); });
      dockInd();
    }
    if (cur === lastChip) return;
    lastChip = cur;
    if (!cur) { var bx = chips[0].closest(".container"); if (bx) bx.scrollLeft = 0; }
    chips.forEach(function (a) {
      var on = a.getAttribute("href").slice(1) === cur;
      if (on) {
        a.setAttribute("aria-current", "true");
        var box = a.closest(".container");
        if (box && box.scrollWidth > box.clientWidth) box.scrollLeft = a.offsetLeft - (box.clientWidth - a.offsetWidth) / 2;
      } else a.removeAttribute("aria-current");
    });
    chipInd();
  }
  addEventListener("scroll", chipScan, { passive: true });
  chipScan();
})();
