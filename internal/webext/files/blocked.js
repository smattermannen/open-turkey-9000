"use strict";

// The block page (§4.10 Blocked page): empty, with in its top right corner
// what the user chose to see (notifications settings): "Blocked", "see why"
// (the block, its list and what kind of entry matched) and what was found,
// and, for a block window, when the page will be available. A block's own
// switch and a password (the block's or the settings') keep back the rest.
const params = new URLSearchParams(location.search);
const target = params.get("url") || "";
// A page blocked for its title or its text would come straight back here,
// so it stays.
const reason = params.get("reason");
const byTitle = reason === "title" || reason === "keyword" || reason === "mirror" || reason === "playlist";

// A list can show a picture instead. Only the daemon's stored images (named
// by their SHA-256) are loaded.
const image = params.get("image") || "";
if (/^[0-9a-f]{64}\.(png|jpg|gif|webp)$/.test(image)) {
  const picture = document.getElementById("picture");
  picture.src = "http://127.0.0.1:47613/image/" + image;
  picture.hidden = false;
}

const KINDS = {
  website: "Blacklist",
  term: "Term",
  phrase: "Phrase",
  ad: "Ad network",
  file: "Local file",
};

// A reason the block page knows without the background (no list to name).
const REASONS = {
  playlist: "Playlist",
  safesearch: "SafeSearch",
};

function at(seconds) {
  const when = new Date(seconds * 1000);
  const pad = (n) => String(n).padStart(2, "0");
  const time = pad(when.getHours()) + ":" + pad(when.getMinutes()); // HH:MM (owner 2026-12-16)
  return when.toDateString() === new Date().toDateString() ? time : when.toLocaleDateString() + " " + time;
}

function show(id, on) {
  document.getElementById(id).hidden = !on;
}

function text(id, value) {
  document.getElementById(id).textContent = value;
}

async function showWhy() {
  let why = null;
  try {
    why = await browser.runtime.sendMessage({ type: "why" });
  } catch (error) {
    return; // the extension is reloading
  }
  if (!why) {
    return;
  }
  if (why.available) {
    text("available", "This page will be available " + at(why.available));
    show("available", true);
  }
  if (why.show === "nothing") {
    return;
  }
  show("blocked", true);
  const kind = KINDS[why.kind] || REASONS[reason] || "";
  if ((why.show !== "why" && why.show !== "found") || (!why.block && !kind)) {
    return;
  }
  show("see", true);
  if (why.block) {
    text("block", "Block: " + why.block + (why.list ? " · " + why.list : ""));
  }
  text("kind", kind);
  const items = Array.isArray(why.items) ? why.items : [];
  show("show-found", items.length > 0);
  const list = document.getElementById("found");
  for (const item of items) {
    const li = document.createElement("li");
    li.textContent = item;
    list.appendChild(li);
  }
  document.getElementById("see").addEventListener("click", () => {
    show("details", document.getElementById("details").hidden);
  });
  document.getElementById("show-found").addEventListener("click", () => {
    show("found", true);
    show("show-found", false);
  });
}

showWhy();

async function check() {
  // Only web addresses: anything else in the query could run as script.
  if (byTitle || !/^https?:\/\//i.test(target)) {
    return;
  }
  try {
    const blocked = await browser.runtime.sendMessage({ type: "still-blocked", url: target });
    if (blocked === false) {
      location.replace(target);
    }
  } catch (error) {
    // The extension is reloading: try again on the next round.
  }
}

check();
setInterval(check, 2000);
