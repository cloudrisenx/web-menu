// Menandai tautan navigasi halaman aktif.
document.querySelectorAll(".anav a").forEach(function (a) {
  var p = location.pathname, h = a.getAttribute("href");
  var on = h === "/admin" ? p === "/admin" || p.indexOf("/admin/items") === 0 : p.indexOf(h) === 0;
  if (on) a.setAttribute("aria-current", "page");
});
