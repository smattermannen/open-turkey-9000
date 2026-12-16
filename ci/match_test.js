// Tests the extension's matching (internal/webext/files/match.js) with Node:
//   node ci/match_test.js
"use strict";
const fs = require("fs");
const path = require("path");
const vm = require("vm");

vm.runInThisContext(fs.readFileSync(path.join(__dirname, "../internal/webext/files/match.js"), "utf8"));
vm.runInThisContext(fs.readFileSync(path.join(__dirname, "../internal/webext/files/social.js"), "utf8"));

const filter = kc9kFilter({ match: ["reddit.com", "my-site.com", "*casino*"], except: ["reddit.com/r/programming"] });
const cases = [
  ["https://www.reddit.com/", true],
  ["https://reddit.com/r/programming/x", false],
  ["https://example.com/", false],
  ["https://news.example.com/bigcasino", true],
  ["not a url", false],
  // Google Translate's proxy: "-" stands for "." and "--" for "-".
  ["https://www-reddit-com.translate.goog/r/funny?_x_tr_sl=auto", true],
  ["https://my--site-com.translate.goog/", true],
  ["https://www-reddit-com.translate.goog/r/programming", false],
  ["https://en-wikipedia-org.translate.goog/wiki/X", false],
  // Web archives.
  ["https://web.archive.org/web/20240101000000/https://www.reddit.com/r/funny/", true],
  ["https://web.archive.org/web/2024id_/https:/reddit.com/", true],
  ["https://web.archive.org/web/*/reddit.com*", true],
  ["https://web.archive.org/web/2024/https://wikipedia.org/", false],
  ["https://web.archive.org/web/https://www.reddit.com/r/funny/", true],
  ["https://web.archive.org/web/https://wikipedia.org/", false],
  ["https://archive.ph/newest/https://old.reddit.com/", true],
  ["https://archive.ph/AbCdE", false],
];

const allowlist = kc9kFilter({ match: ["*.*"], except: ["wikipedia.org"] });
cases.push(["https://news.ycombinator.com/", true, allowlist]);
cases.push(["https://en.wikipedia.org/wiki/X", false, allowlist]);
// R-LIST-3: the default exception file://* never spares a web address.
const withFiles = kc9kFilter({ match: ["reddit.com"], except: ["file://*"] });
cases.push(["https://www.reddit.com/", true, withFiles]);

const failed0 = [];
// The index (kc9kIndex) answers exactly as testing every entry's regular
// expression would, and costs about the same with 100,000 entries.
{
  const entries = ["reddit.com", "*.zzz", "*.example.org", "news.ycombinator.com", "youtube.com/shorts",
    "*.tumblr.com/tagged", "*casino*", "google.com/*q=*unicorn*", "a.b.c.d", "file://*", "https://imgur.com",
    "*.*", "x.com/home", "co.uk"];
  const urls = ["https://www.reddit.com/r/x", "https://old.reddit.com", "https://reddit.com.evil.net/",
    "https://notreddit.com/", "https://site.zzz/", "https://zzz/", "https://example.org/", "https://a.example.org/z",
    "https://news.ycombinator.com/item", "https://youtube.com/shorts/abc", "https://m.youtube.com/shorts/x",
    "https://youtube.com/watch", "https://staff.tumblr.com/tagged/art", "https://tumblr.com/tagged",
    "https://bigcasino.net", "https://google.com/search?q=pink+unicorn", "https://e.a.b.c.d/", "https://imgur.com/a",
    "https://reddit.com:8080/", "https://reddit.com?x=1", "https://x.com/home", "https://bbc.co.uk/", "ftp://reddit.com/f"];
  const naive = (list, url) => list.map(kc9kCompile).some((rule) => rule.test(kc9kTarget(url)));
  for (let n = 0; n < 300; n++) {
    const list = entries.filter((_, i) => (n * 2654435761 >>> i) % 3 === 0 || i === n % entries.length).slice(0, 1 + n % 8);
    if (list.includes("*.*")) {
      continue;
    }
    const index = kc9kIndex(list);
    for (const url of urls) {
      if (kc9kIndexTest(index, kc9kTarget(url)) !== naive(list, url)) {
        failed0.push(JSON.stringify(list) + " " + url);

      }
    }
  }
  const big = [];
  for (let i = 0; i < 100000; i++) {
    big.push("site" + i + ".example" + (i % 7 === 0 ? "/path" + i : ""));
  }
  const bigIndex = kc9kFilter({ match: big });
  const start = Date.now();
  for (let i = 0; i < 1000; i++) {
    kc9kMatches(bigIndex, "https://cdn" + i + ".static.example.net/script.js?v=" + i);
  }
  const each = (Date.now() - start) / 1000;
  if (each > 1) {
    failed0.push("100,000 entries: " + each + " ms per address");
  }
  if (!kc9kMatches(bigIndex, "https://www.site99999.example/") || !kc9kMatches(bigIndex, "https://site14.example/path14/x")) {
    failed0.push("the big index misses its own entries");
  }
}

// The word index (kc9kWordIndex) counts exactly as each term's regular
// expression does, and reads a long page with 1,000 terms quickly.
{
  const vocab = ["dice", "dicestar", "xdice", "casino", "Casinos", "bet", "betting", "abet", "Ångström", "naïve",
    "18", "x18x", "cat", "long", "abcab", "ab", "b", "dicedice"];
  const terms = ["dice", "dice*", "*dice", "*dice*", "casino*", "bet", "*bet", "b*t", "a*c*b", "ab*b", "ångström",
    "NAÏVE", "18", "18+", "long cat", "*", "c*", "(long, big) cat"];
  let seed = 7;
  const rand = (n) => {
    seed = (seed * 1103515245 + 12345) & 0x7fffffff;
    return seed % n;
  };
  for (let n = 0; n < 200; n++) {
    const words = [];
    for (let w = 0; w < 30; w++) {
      words.push(vocab[rand(vocab.length)]);
    }
    const text = words.join([" ", ", ", "-", ". ", "\n"][rand(5)]);
    const chosen = terms.filter(() => rand(2) === 0);
    const matchers = kc9kKeywordMatchers(chosen);
    const plain = matchers.slice(); // without the index: every term's own count
    const want = kc9kTextHits(plain, text);
    const got = kc9kTextHits(matchers, text);
    if (want.distinct !== got.distinct || want.total !== got.total) {
      failed0.push("word index on " + JSON.stringify(chosen) + ": " + JSON.stringify(got) + " want " + JSON.stringify(want));
    }
  }
  const many = [];
  for (let i = 0; i < 1000; i++) {
    many.push(["term" + i, "pre" + i + "*", "*suf" + i, "x" + i + "*y"][i % 4]);
  }
  const page = [];
  for (let i = 0; i < 20000; i++) {
    page.push("word" + (i % 997), "pre" + (i % 1500) + "fix");
  }
  const big = kc9kKeywordMatchers(many);
  const started = Date.now();
  const hits = kc9kTextHits(big, page.join(" "));
  const took = Date.now() - started;
  if (took > 200 || hits.distinct === 0) {
    failed0.push("1,000 terms on 40,000 words took " + took + " ms, " + JSON.stringify(hits));
  }
  // Principle 9: a typical page (3,000 words) with 1,000 rendered terms and
  // 100 phrases is judged in under 50 ms in all.
  const typicalTerms = [];
  for (let i = 0; i < 1000; i++) {
    typicalTerms.push(i % 10 === 0 ? "long term" + i : "term" + i);
  }
  const typicalPhrases = [];
  for (let i = 0; i < 100; i++) {
    typicalPhrases.push(kc9kPhraseMatcher({ sets: [{ terms: ["alpha" + i, "beta" + i] }, { terms: ["gamma" + i] },
      { terms: ["delta" + i], necessary: false }] }));
  }
  const typical = [];
  for (let i = 0; i < 3000; i++) {
    typical.push(["the", "a", "term" + (i % 1200), "alpha" + (i % 150), "gamma" + (i % 130), "word"][i % 6]);
  }
  const typicalText = typical.join(" ");
  const typicalMatchers = kc9kKeywordMatchers(typicalTerms);
  let slowest = 0;
  for (let round = 0; round < 5; round++) { // the slowest of 5, after warm-up
    const text = typicalText + " round" + round; // new text: split again
    const t0 = Date.now();
    kc9kTextHits(typicalMatchers, text);
    for (const phrase of typicalPhrases) {
      phrase.test(text);
    }
    if (round > 0) {
      slowest = Math.max(slowest, Date.now() - t0);
    }
  }
  if (slowest > 50) {
    failed0.push("a typical page with 1,000 terms and 100 phrases took " + slowest + " ms (> 50)");
  }
  console.log("typical page judged in " + slowest + " ms");

  // Principle 9 (no single piece of work in a page over 16 ms): a huge page
  // (40,000 words) with 1,000 terms (some of several words) and 100
  // phrases, judged in steps as the content script does (a few ms of steps
  // at a time): no step over 16 ms, the same result as in one go.
  const hugeLists = kc9kCompileLists([
    { id: 1, text: many.concat(["long term7", "long term9"]), actions: [{ action: "block", distinct: 3 }] },
    { id: 2, phrases: typicalPhrases.map((_p, i) => ({ sets: [{ terms: ["alpha" + i] }, { terms: ["gamma" + i] }] })),
      phrase_scope: ["text"], actions: [{ action: "greyscale" }] },
    { id: 3, text: ["nowhere"], except: { text: ["absent one", "absent two"] }, actions: [{ action: "block" }] },
  ]);
  // Each step's time is its fastest over the timed rounds: a step that does
  // too much is slow every round, while a shared runner's pause (garbage
  // collection, another job) hits one round's step only (A17: one 52.5 ms
  // step seen once in CI).
  const times = []; // times[step] = ms of each timed round
  let same = true;
  for (let round = 0; round < 4; round++) {
    const hugePage = { url: "https://example.org/", title: "t", text: page.join(" ") + " alpha3 gamma3 long term7 r" + round };
    const steps = kc9kListMatchesSteps(hugeLists, hugePage);
    let r;
    let stepped = 0;
    do {
      const t0 = process.hrtime.bigint();
      r = steps.next();
      const ms = Number(process.hrtime.bigint() - t0) / 1e6;
      if (round > 0) {
        (times[stepped] = times[stepped] || []).push(ms);
      }
      stepped++;
    } while (!r.done);
    const once = kc9kListMatches(hugeLists, hugePage);
    same = same && JSON.stringify(r.value.map((m) => [m.list.id, m.actions])) ===
      JSON.stringify(once.map((m) => [m.list.id, m.actions])) && once.length === 2 && stepped > 40;
  }
  let worst = 0;
  let worstAt = 0;
  let worstOnce = 0;
  times.forEach((t, i) => {
    const fastest = Math.min(...t);
    worstOnce = Math.max(worstOnce, ...t);
    if (fastest > worst) {
      worst = fastest;
      worstAt = i;
    }
  });
  if (worst > 16 || !same) {
    failed0.push("a huge page judged in steps: slowest step " + worst.toFixed(1) + " ms, same result " + same);
  }
  console.log("huge page: slowest step " + worst.toFixed(1) + " ms (step " + worstAt + "; slowest single run " +
    worstOnce.toFixed(1) + " ms)");
}

// §3.9 strongest action across blocks: consequence > close tab > image >
// redirect > block page; look actions only when none applies.
{
  const rule = (id, block, action) => ({ id, block, name: "L", url: ["example.com"], title: [], text: [],
    actions: [{ action, distinct: 1, hits: 1, param: action === "redirect" ? "https://x.org/" : "" }],
    except: { url: [], title: [], text: [] } });
  const page = { url: "https://example.com/" };
  const outcome = (...rules) => kc9kOutcome(kc9kListMatches(kc9kCompileLists(rules), page));
  const a = outcome(rule(1, "a", "block"), rule(2, "b", "redirect"), rule(3, "c", "greyscale"));
  const b = outcome(rule(1, "a", "redirect"), rule(2, "b", "close-tab"));
  const c = outcome(rule(1, "a", "close-tab"), rule(2, "b", "logout"));
  const d = outcome(rule(1, "a", "greyscale"));
  if (a.page !== "redirect" || b.page !== "close-tab" || !c.device || kc9kTakesAway(d)) {
    failed0.push("strongest action across blocks: " + JSON.stringify([a, b, c, d]));
  }
}

// §3.9 Mode action and custom action (owner 2026-11-17): a Mode action is a
// device action (the browser closes, the daemon runs the mode); a custom
// action takes nothing away, yet is reported so the daemon runs it.
{
  const rule = (id, action) => ({ id, block: "b", name: "L", url: ["example.com"], title: [], text: [],
    actions: [{ action, distinct: 1, hits: 1, param: "", minutes: 0 }], except: { url: [], title: [], text: [] } });
  const outcome = (...rules) => kc9kOutcome(kc9kListMatches(kc9kCompileLists(rules), { url: "https://example.com/" }));
  const mode = outcome(rule(1, "mode"));
  const custom = outcome(rule(2, "custom"));
  const both = outcome(rule(3, "block"), rule(4, "custom"));
  if (!mode.device || !custom.custom || kc9kTakesAway(custom) || custom.lists[0].actions[0] !== "custom" ||
    both.page !== "block" || !both.custom || both.lists.length !== 2) {
    failed0.push("mode and custom actions: " + JSON.stringify([mode, custom, both]));
  }
}

// §3.9 rate: matches per 1,000 words, on pages of at least 200 words.
{
  const rated = (rate) => kc9kCompileLists([{
    id: 11, block: "b", name: "Words", url: [], title: [], text: ["casino"],
    actions: [{ action: "block", distinct: 1, hits: 1, rate }], except: { url: [], title: [], text: [] },
  }]);
  const page = (n, of) => ({ url: "https://example.com/", title: "",
    text: Array.from({ length: of }, (_, i) => (i < n ? "casino" : "word")).join(" ") });
  const acts = (rate, p) => kc9kListMatches(rated(rate), p).length > 0;
  if (!acts(0, page(1, 50)) || acts(10, page(1, 150)) || !acts(10, page(3, 300)) || acts(20, page(3, 300)) ||
    kc9kTestReport([Object.assign(rated(20)[0], { test: true })], page(3, 300))[0].actions[0].met) {
    failed0.push("rate");
  }
}

// R-LIST-5: case and accents ignored, look-alike letters read as Latin.
{
  const list = kc9kCompileLists([{
    id: 9, block: "b", name: "Words", url: [], title: ["cafe"], text: ["naive", "paypal", "über*"],
    actions: [{ action: "block", distinct: 1, hits: 1 }], except: { url: [], title: [], text: [] },
  }]);
  const hit = (title, text) => kc9kListMatches(list, { url: "https://example.com/", title, text }).length > 0;
  if (!hit("Café de Flore", "") || !hit("", "a NAÏVE idea") || !hit("", "log in to раураl now") ||
    !hit("", "Ubernacht") || hit("", "nothing here") || kc9kFold("ΡΟΚΕR") !== "poker") {
    failed0.push("R-LIST-5 folding");
  }
  if (!kc9kPhraseMatcher({ sets: [{ terms: ["crème"] }, { terms: ["brulee"] }] }).test(kc9kFold("Creme Brûlée"))) {
    failed0.push("R-LIST-5 folding in phrases");
  }
}

// R-LIST-5, more look-alikes: capitals read by their own look, small
// capitals, Armenian, fullwidth and mathematical letters, and invisible
// characters inside a word.
{
  const folds = {
    "ΗΟΤ": "hot", "ΝΕΤFLΙΧ": "netflix", "ᴅɪᴄᴇ": "dice", "ｄｉｃｅ": "dice", "𝐝𝐢𝐜𝐞": "dice",
    "𝔡𝔦𝔠𝔢": "dice", "ⓓⓘⓒⓔ": "dice", "d\u200Bi\u00ADc\u2060e": "dice", "ﬁnance": "finance",
    "İstanbul": "istanbul", "һօս": "hou", "саsіnо": "casino", "СОКЕ": "coke",
  };
  for (const [input, want] of Object.entries(folds)) {
    if (kc9kFold(input) !== want) {
      failed0.push("R-LIST-5 fold " + JSON.stringify(input) + " = " + JSON.stringify(kc9kFold(input)) + ", want " + want);
    }
  }
  const list = kc9kCompileLists([{
    id: 10, block: "b", name: "Words", url_terms: ["casino"], title: ["dice"], text: ["poker"],
    actions: [{ action: "block", distinct: 1, hits: 1 }], except: { url: [], title: [], text: [] },
  }]);
  const hit = (url, title, text) => kc9kListMatches(list, { url, title, text }).length > 0;
  if (!hit("https://example.com/", "free ᴅɪᴄᴇ here", "") || !hit("https://example.com/", "", "Ｐｏｋｅｒ night") ||
    !hit("https://example.com/", "", "online p\u200Boker") || !hit("https://example.com/?q=%D1%81asino", "", "") ||
    hit("https://example.com/", "dicehub", "") || hit("https://example.com/", "", "poke\u200Br\u200Bs") ||
    hit("https://example.com/", "a normal page", "nothing to see")) {
    failed0.push("R-LIST-5 look-alikes in a list");
  }
  // A term written with look-alikes is folded the same way.
  const typed = kc9kCompileLists([{
    id: 11, block: "b", name: "Words", url: [], title: [], text: ["ΡΟΚΕR"],
    actions: [{ action: "block", distinct: 1, hits: 1 }], except: { url: [], title: [], text: [] },
  }]);
  if (kc9kListMatches(typed, { url: "https://example.com/", title: "", text: "Poker!" }).length === 0) {
    failed0.push("R-LIST-5 a term in look-alikes");
  }
}

// Phrases: the examples of SPEC R-PHRASE-1 to 8.
{
  const P = (sets, length) => ({ sets: sets.map((terms) => Array.isArray(terms) ? { terms, necessary: true } : terms), length });
  const phraseCases = [
    [P([["paint", "bright"], ["wooden", "boat"]]), "Let's paint boat", true],
    [P([["paint", "bright"], ["wooden", "boat"]]), "Let's paint, boat!", false],
    [P([["long cat", "neko"], ["running", "sitting"]]), "long cat running", true],
    [P([["long cat", "neko"], ["running", "sitting"]]), "long cat neko", false],
    [P([["long cat", "neko"], ["running", "sitting"]]), "a long-cat sitting here", true],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "big and long gorilla", true],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "big gorilla", true],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "big, very long gorilla", true],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "big. A gorilla", false],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "gorilla big", false],
    [P([["big-", "strong"], ["-gorilla", "cat"]]), "strong cat", true],
    [P([["-gorilla", "cat"], ["jumping", "river"]]), "jumping gigantic gorilla", false],
    [P([["-gorilla", "cat"], ["jumping", "river"]]), "jumping gorilla", false],
    [P([["-gorilla", "cat"], ["jumping", "river"]]), "cat jumping", true],
    [P([["red"], ["car"], { terms: ["big"], necessary: false }], 3), "red car", false],
    [P([["red"], ["car"], { terms: ["big"], necessary: false }], 3), "big red car", true],
    [P([["red"], ["car"], { terms: ["big"], necessary: false }]), "car red", true],
    [P([["dice*"], ["video*"]]), "dicestar videos", true],
    [P([["dice*"], ["video*"]]), "dicestar\nvideos", false],
    [P([["let's"], ["go"]]), "Let's go", true],
    // Owner 2026-12-16: terms written together, with no space, match too.
    [P([["step"], ["dad"]]), "my stepdad came", true],
    [P([["step"], ["dad"]]), "Stepdad", true],
    [P([["step"], ["dad"]]), "dadstep", true],
    [P([["step"], ["dad"]]), "step dad", true],
    [P([["step"], ["dad"]]), "stepdads", false],
    [P([["step"], ["dad"]]), "misstepdad", false],
    [P([["step"], ["dad"]]), "stepstep", false],
    [P([["step", "dad"], ["x"]]), "stepdad", false],
    [P([["big"], ["red"], ["car"]]), "a bigred car", true],
    [P([["big"], ["red"], ["car"]]), "bigredcar", true],
    [P([["big-"], ["-gorilla"]]), "biggorilla", true],
    [P([["-gorilla"], ["big-"]]), "gorillabig", false],
    [P([["red"], ["car"], { terms: ["big"], necessary: false }], 3), "redcar", false],
    [P([["red"], ["car"], { terms: ["big"], necessary: false }], 3), "big redcar", true],
  ];
  for (const [phrase, text, want] of phraseCases) {
    if (kc9kPhraseMatcher(phrase).test(text) !== want) {
      failed0.push("phrase " + JSON.stringify(phrase.sets) + " on " + JSON.stringify(text) + ": want " + want);
    }
  }
  // §4.3: any number of term sets (the old bit mask stopped at 31).
  const manySets = [];
  for (let i = 0; i < 40; i++) {
    manySets.push(["w" + i]);
  }
  const manyWords = manySets.map((t) => t[0]).join(" ");
  if (!kc9kPhraseMatcher(P(manySets)).test(manyWords) || kc9kPhraseMatcher(P(manySets)).test(manyWords.replace(" w35 ", " x "))) {
    failed0.push("a phrase of 40 term sets");
  }
  const inUrl = kc9kPhraseMatcher(P([["long cat"], ["video"]]), "url");
  if (!inUrl.test("https://example.com/long-cat_video?x=1") || !inUrl.test("https://example.com/long%20cat/video")) {
    failed0.push("a phrase in a decoded address");
  }
  if (kc9kPhraseCheck(P([["-gorilla"], ["x"]])) === "" || kc9kPhraseCheck(P([["a-"], ["-b"]])) !== "" ||
    kc9kPhraseCheck(P([["-a-"], ["b"]])) === "" || kc9kPhraseCheck(P([["a"]])) === "" ||
    kc9kPhraseCheck(P([["big-", "-gorilla"], ["cat"]])) === "" || kc9kPhraseCheck(P([["-m-"], ["a"], ["b"]])) === "" ||
    kc9kPhraseCheck(P([["a-"], ["-m-"], ["-b"]])) !== "") {
    failed0.push("kc9kPhraseCheck");
  }
}

// A phrase set as a rule: an action needs its number of different phrases;
// the block's exceptions spare the page (R-LIST-1, R-PHRASE-9).
{
  const rule = (distinct, except) => kc9kCompileLists([{
    id: -1, block: "b", name: "Boat", url: [], title: [], text: [],
    phrases: [
      { sets: [{ terms: ["paint"], necessary: true }, { terms: ["boat"], necessary: true }] },
      { sets: [{ terms: ["big-"], necessary: true }, { terms: ["-gorilla"], necessary: true }] },
    ],
    phrase_scope: ["text"], actions: [{ action: "block", distinct, hits: 1 }],
    except: except || { url: [], title: [], text: [] },
  }]);
  const page = { url: "https://example.com/", title: "", text: "Let's paint boat. A big grey gorilla." };
  if (kc9kListMatches(rule(1), page).length !== 1 || kc9kListMatches(rule(2), page).length !== 1 ||
    kc9kListMatches(rule(3), page).length !== 0) {
    failed0.push("a phrase set's threshold counts different phrases");
  }
  if (kc9kListMatches(rule(1), { url: page.url, title: "" }).length !== 0) {
    failed0.push("a text phrase set acted before the text was read");
  }
  if (kc9kListMatches(rule(1, { url: ["example.com"], title: [], text: [] }), page).length !== 0) {
    failed0.push("a block's exception didn't spare a page from its phrase set");
  }
  if (!kc9kReadsPage(rule(1))) {
    failed0.push("a text phrase set doesn't make the page be read");
  }
  // §3.2 test mode for a phrase set: it never acts, and the report names
  // the phrases found and whether each action would apply.
  const testing = kc9kCompileLists([{
    id: -2, block: "b", name: "Boat", test: true, url: [], title: [], text: [],
    phrases: [{ sets: [{ terms: ["paint"], necessary: true }, { terms: ["boat"], necessary: true }] },
      { sets: [{ terms: ["big-"], necessary: true }, { terms: ["-gorilla"], necessary: true }] }],
    phrase_scope: ["text"], actions: [{ action: "block", distinct: 2, hits: 1 }, { action: "greyscale", distinct: 3, hits: 1 }],
    except: { url: [], title: [], text: [] },
  }]);
  const report = kc9kTestReport(testing, page);
  if (kc9kListMatches(testing, page).length !== 0 || report.length !== 1 || report[0].distinct !== 2 ||
    !report[0].actions[0].met || report[0].actions[1].met) {
    failed0.push("phrase set test mode: " + JSON.stringify(report));
  }
}

let failed = failed0.length;
for (const line of failed0) {
  console.error("index: " + line);
}
for (const [url, want, f] of cases) {
  const got = kc9kMatches(f || filter, url);
  if (got !== want) {
    failed++;
    console.log(`FAIL: ${url}: got ${got}, want ${want}`);
  }
}
// Page keywords: [keyword, text, want].
const keywordCases = [
  ["18+", "This site is 18+ only", true],
  ["18+", "Item 1118+ in stock", false],
  ["18+", "page 18+3", true],
  ["dice", "free dice here", true],
  ["dice", "Dicehub", false],
  ["dice", "DICE.", true],
  ["*dice*", "visit dicehub today", true],
  ["dice*", "a dicestar", true],
  ["dice*", "xdice", false],
  ["*dice", "xdice", true],
  ["spam", "SPAM content", true],
  ["spam", "spamish", false],
  ["free money", "get free   money now", true],
  ["free money", "freemoney", false],
  ["hentai", "ヘンタイ hentai!", true],
  ["café", "the cafés", false],
  ["café", "le café ouvert", true],
  // Word combinations: a word of one group right next to one of the other.
  ["cars(red, big, blue, beautiful)", "red beautiful cars", true],
  ["cars(red, big, blue, beautiful)", "Big cars for sale", true],
  ["cars(red, big, blue, beautiful)", "cars, big and red", false],
  ["cars(red, big, blue, beautiful)", "red cars", true],
  ["cars(red, big, blue, beautiful)", "cheap cars", false],
  ["cars(red, big, blue, beautiful)", "red car", false],
  ["car*(red, big)", "red carpets", true],
  ["car*(red, big)", "big   cars", true],
  ["car*(red, big)", "big scars", false],
  ["(car, lambo*, ferrari)(red, big, beautiful)", "a beautiful Lamborghini", true],
  ["(car, lambo*, ferrari)(red, big, beautiful)", "ferrari red", true],
  ["(car, lambo*, ferrari)(red, big, beautiful)", "a red toyota", false],
  ["(car, lambo*, ferrari)(red, big, beautiful)", "a cheap red car", true],
  ["(red, big) cars", "big cars", true],
  ["car(cheap)", "cheap car", true],
  ["car(cheap)", "car cheap", true],
  ["car(cheap)", "cheap reliable car", false],
  ["car(cheap)", "cheapest car", false],
  ["car(cheap)", "cheap", false],
  ["car(cheap)", "car", false],
  ["car (very cheap)", "a very cheap car", true],
  ["car (very cheap)", "a cheap car", false],
  // Several boxes, each needing a number of different words of it.
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "a big bright sport car", true],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "small sheep bright nieces", true],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "a big sport car", false],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "a big big sport car", false],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "big bright car, sport", false],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "big bright car and sport", false],
  ["(car, lambo*, sheep)(big, small, bright):2(sport, wooden, *niece*)", "big bright car", false],
  ["(car, lambo*) (big, small, bright):2 (sport, wooden)", "Wooden, a bright big Lamborghini sport", true],
  ["(a, b, c):2", "c a", true],
  ["(a, b, c):2", "a a", false],
  ["(a, b, c):3", "b c a b", true],
  // A word in two boxes goes to one of them.
  ["(red, big)(big, car)", "big", false],
  ["(red, big)(big, car)", "big red", true],
  ["(red, big)(big, car)", "big big", false],
  ["(red, big):2(big, car)", "red big car", true],
  ["(red, big):2(big, car)", "red big", false],
];
for (const [keyword, text, want] of keywordCases) {
  const got = kc9kCountKeywords(text, [keyword]) === 1;
  if (got !== want) {
    failed++;
    console.log(`FAIL: keyword ${keyword} in "${text}": got ${got}, want ${want}`);
  }
}

// Lists: distinct keywords count once each, and thresholds apply per action.
let checks = 0;
const text = "spam spam spam spam 18+";
const check = (name, got, want) => {
  checks++;
  if (JSON.stringify(got) !== JSON.stringify(want)) {
    failed++;
    console.log(`FAIL: ${name}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
  }
};
const none = { url: [], title: [], text: [] };
check("repeats count once", kc9kCountKeywords(text, ["spam", "18+", "dice"]), 2);
const words = kc9kCompileLists([{
  url: [], title: [], text: ["spam", "18+", "dice"],
  actions: [{ action: "block", distinct: 3 }, { action: "greyscale", distinct: 1 }, { action: "no-images", distinct: 2 }],
  except: { url: ["wikipedia.org"], title: [], text: [] },
}]);
const at = (url, extra) => Object.assign({ url, title: "" }, extra);
check("thresholds", kc9kListActions(words, at("https://example.com/", { text })), { greyscale: true, "no-images": true });
check("three different block", kc9kListActions(words, at("https://example.com/", { text: text + " dice" })).block, true);
check("excepted site", kc9kListActions(words, at("https://en.wikipedia.org/wiki/X", { text: text + " dice" })), {});
check("text unknown yet", kc9kListActions(words, { url: "https://example.com/" }), {});
check("not a web page", kc9kListActions(words, at("about:blank", { text })), {});

// Hits count repeats: block at 1 different word but 5 times in all.
const often = kc9kCompileLists([{
  url: [], title: [], text: ["spam", "18+"], except: none,
  actions: [{ action: "block", distinct: 1, hits: 5 }, { action: "greyscale", distinct: 2, hits: 3 }],
}]);
check("too few hits", kc9kListActions(often, at("https://a.com/", { text: "spam spam spam spam" })), {});
check("enough hits", kc9kListActions(often, at("https://a.com/", { text: "spam spam spam spam SPAM" })), { block: true });
check("hits and different words", kc9kListActions(often, at("https://a.com/", { text: "spam 18+ spam" })), { greyscale: true });
check("a run counts once", kc9kTextHits(kc9kKeywordMatchers(["(car)(red, big, blue):2"]), "red big blue car. big car, red. blue red car big"), { distinct: 1, total: 2 });
check("a combination counts once per pair", kc9kTextHits(kc9kKeywordMatchers(["car(red, big)"]), "red car, big car, big red car, car"), { distinct: 1, total: 3 });
check("not a combination", ["cars", "cars(red, )", "a, b(c)", "(a)", "(a, b):0", "(a)(b", "a(b)c:2", "(a):x", ")(a)(b)", "(a))(b)"].map(kc9kCombination), [null, null, null, null, null, null, null, null, null, null]);
check("combination boxes", kc9kCombination(" (car, lambo*) ( red ,big beautiful):2 (x) cars"), [
  { terms: ["car", "lambo*"], min: 1 }, { terms: ["red", "big beautiful"], min: 2 }, { terms: ["x"], min: 1 }, { terms: ["cars"], min: 1 }]);
check("one box needing two", kc9kCombination("(a, b):2"), [{ terms: ["a", "b"], min: 2 }]);
check("hits are whole words",kc9kTextHits(kc9kKeywordMatchers(["dice", "*dice*"]), "dice dicehub DICE"), { distinct: 2, total: 5 });

// An address list takes every action at once, whatever the thresholds.
const sites = kc9kCompileLists([{
  url: ["reddit.com", "*casino*"], title: ["youtube"], text: [],
  actions: [{ action: "block", distinct: 5 }, { action: "greyscale", distinct: 5 }], except: none,
}]);
check("address", kc9kListActions(sites, { url: "https://old.reddit.com/r/x" }), { block: true, greyscale: true });
check("address pattern", kc9kListActions(sites, { url: "https://bigcasino.example/" }).block, true);
check("title", kc9kListActions(sites, { url: "https://example.com/", title: "YouTube - Video" }).block, true);
check("title is a whole word", kc9kListActions(sites, { url: "https://example.com/", title: "myyoutube" }), {});
check("other site", kc9kListActions(sites, { url: "https://example.com/", title: "News", text: "youtube" }), {});

// R-PHRASE-6: a term list that looks at the url reads the decoded address
// as words, its separators as blank space; whole words still.
const urlTerms = kc9kCompileLists([{
  url: [], url_terms: ["long cat", "dice"], title: [], text: [],
  actions: [{ action: "block", distinct: 5 }], except: { url: [], title: [], text: [], url_terms: ["lecture"] },
}]);
check("R-PHRASE-6 term in the address", kc9kListActions(urlTerms, { url: "https://example.com/videos/long-cat_2?q=x" }).block, true);
check("R-PHRASE-6 decoded first", kc9kListActions(urlTerms, { url: "https://example.com/search?q=long%20cat" }).block, true);
check("R-PHRASE-6 plus is a space", kc9kListActions(urlTerms, { url: "https://example.com/search?q=long+cat" }).block, true);
check("R-PHRASE-6 whole words", kc9kListActions(urlTerms, { url: "https://dicehub.example/" }), {});
check("R-PHRASE-6 domain words", kc9kListActions(urlTerms, { url: "https://www.dice.example/" }).block, true);
check("R-PHRASE-6 url term exception", kc9kListActions(urlTerms, { url: "https://example.com/lecture/long-cat" }), {});
check("R-PHRASE-6 needs no page text", kc9kReadsPage(urlTerms), false);

// Exceptions by title or text wait until the page is read, then spare it.
const spared = kc9kCompileLists([{
  url: ["youtube.com"], title: [], text: [], actions: [{ action: "block", distinct: 1 }],
  except: { url: [], title: ["lecture"], text: ["tutorial"] },
}]);
check("waits for the title", kc9kListActions(spared, { url: "https://youtube.com/watch" }), {});
check("waits for the text", kc9kListActions(spared, { url: "https://youtube.com/watch", title: "Cats" }), {});
check("blocked once read", kc9kListActions(spared, { url: "https://youtube.com/watch", title: "Cats", text: "cats" }).block, true);
check("title exception", kc9kListActions(spared, { url: "https://youtube.com/watch", title: "Lecture 3", text: "" }), {});
check("text exception", kc9kListActions(spared, { url: "https://youtube.com/watch", title: "X", text: "a tutorial" }), {});
check("reads the page", [kc9kReadsPage(spared), kc9kReadsPage(kc9kCompileLists([{ url: ["a.com"], actions: [] }]))], [true, false]);

// The strongest page action wins; device actions and the lists to report.
const many = kc9kCompileLists([
  { id: 1, url: ["a.com"], actions: [{ action: "block" }, { action: "greyscale" }] },
  { id: 2, url: ["a.com/x"], actions: [{ action: "redirect", param: "https://calm.example/" }] },
  { id: 3, url: ["a.com/x/y"], actions: [{ action: "monk", minutes: 30 }, { action: "image", param: "abc.png" }] },
  { id: 4, url: ["grey.com"], actions: [{ action: "greyscale" }] },
]);
const outcome = (url) => kc9kOutcome(kc9kListMatches(many, { url }));
check("block alone", outcome("https://a.com/"), { device: false, page: "block", param: "", lists: [{ id: 1, actions: ["block"], found: { kind: "website", items: ["a.com"] } }] });

// What was found, for the block page (§4.10 Blocked page).
{
  const found = (rules, page) => kc9kListMatches(kc9kCompileLists(rules), page).map((m) => m.found);
  const act = [{ action: "block" }];
  check("found: the website entry", found([{ id: 1, url: ["x.org", "*.b.com"], actions: act }], { url: "https://www.m.b.com/p" }),
    [{ kind: "website", items: ["*.b.com"] }]);
  check("found: an entry with a path", found([{ id: 1, url: ["c.com/r/fun"], actions: act }], { url: "https://c.com/r/fun/1" }),
    [{ kind: "website", items: ["c.com/r/fun"] }]);
  check("found: terms in the text", found([{ id: 1, text: ["cat", "dog", "bird"], actions: act }],
    { url: "https://e.com/", title: "", text: "a cat and a dog" }), [{ kind: "term", items: ["cat", "dog"] }]);
  check("found: a term in the title", found([{ id: 1, title: ["news"], actions: act }],
    { url: "https://e.com/", title: "Daily news" }), [{ kind: "term", items: ["news"] }]);
  check("found: a term in the address", found([{ id: 1, url_terms: ["shop"], actions: act }],
    { url: "https://e.com/shop/1" }), [{ kind: "term", items: ["shop"] }]);
  // Owner 2026-12-15: a phrase is shown by its name, with its text.
  check("found: a named phrase", found([{ id: -1, phrase_scope: ["text"], actions: act,
    phrases: [{ name: "Paint", sets: [{ terms: ["red"], necessary: true }, { terms: ["car"], necessary: true }] }] }],
    { url: "https://e.com/", title: "", text: "a red car" }), [{ kind: "phrase", items: ["Paint: [red] [car]"] }]);
}
check("redirect beats block", [outcome("https://a.com/x").page, outcome("https://a.com/x").param], ["redirect", "https://calm.example/"]);
check("image and a device action", [outcome("https://a.com/x/y").page, outcome("https://a.com/x/y").device, outcome("https://a.com/x/y").lists.length], ["image", true, 3]);
check("greyscale takes nothing away", kc9kTakesAway(outcome("https://grey.com/")), false);

const total = cases.length + keywordCases.length + checks;
console.log(failed ? `${failed} of ${total} failed` : `all ${total} passed`);
process.exit(failed ? 1 : 0);

// Proxies of any kind: a full address in the query or the path.
{
  const f = kc9kFilter({ match: ["reddit.com"], except: [] });
  const proxied = [
    ["https://someproxy.example/browse.php?u=https%3A%2F%2Fwww.reddit.com%2Fr%2Ffunny", true],
    ["https://proxy.example/?url=https://old.reddit.com/", true],
    ["https://proxy.example/go?b64=" + Buffer.from("https://reddit.com/r/x").toString("base64"), true],
    ["https://proxy.example/fetch/https://reddit.com/r/x", true],
    ["https://proxy.example/?url=https://wikipedia.org/", false],
    // Searching for an address is not visiting it.
    ["https://www.google.com/search?q=https://reddit.com/", false],
    ["https://duckduckgo.com/?q=https%3A%2F%2Freddit.com", false],
    ["https://example.com/?ref=reddit.com", false],
  ];
  for (const [url, want] of proxied) {
    if (kc9kMatches(f, url) !== want) {
      console.error("FAIL proxy", url, "want", want);
      process.exitCode = 1;
    }
  }
  if (kc9kDirectly(() => kc9kMatches(f, "https://proxy.example/?url=https://reddit.com/")) !== false) {
    console.error("FAIL kc9kDirectly still unwraps");
    process.exitCode = 1;
  }
}

// Test mode: a list in test mode never acts, and reports what it found.
{
  const compiled = kc9kCompileLists([{
    id: 7, block: "b", name: "Words", test: true, url: [], title: [], text: ["casino", "poker", "*bet*"],
    actions: [{ action: "greyscale", distinct: 1, hits: 1 }, { action: "block", distinct: 2, hits: 5 }],
    except: { url: [], title: [], text: [] },
  }]);
  const page = { url: "https://example.com/", title: "", text: "casino casino poker and betting" };
  const report = kc9kTestReport(compiled, page);
  const ok = kc9kListMatches(compiled, page).length === 0 && report.length === 1 &&
    report[0].distinct === 3 && report[0].total === 4 && report[0].entries[0].entry === "casino" &&
    report[0].entries[0].count === 2 && report[0].actions[0].met === true && report[0].actions[1].met === false;
  if (!ok) {
    console.error("FAIL test mode report", JSON.stringify(report));
    process.exitCode = 1;
  }
  if (kc9kTimeLeft(42) !== "42s" || kc9kTimeLeft(125) !== "2m" || kc9kTimeLeft(3 * 3600) !== "3h") {
    console.error("FAIL kc9kTimeLeft");
    process.exitCode = 1;
  }
}

// Social media settings.
if (typeof kc9kSocialRedirect === "function") {
  const on = ["youtube:no-shorts", "youtube:no-home", "instagram:messages-only", "x:no-explore", "youtube:playlist=PLabcdefghij12"];
  const redirects = [
    ["https://www.youtube.com/shorts/abc", "https://www.youtube.com/"],
    ["https://www.youtube.com/", "https://www.youtube.com/feed/subscriptions"],
    ["https://www.youtube.com/feed/subscriptions", ""],
    ["https://www.instagram.com/explore/", "https://www.instagram.com/direct/inbox/"],
    ["https://www.instagram.com/direct/t/123", ""],
    ["https://www.instagram.com/accounts/login/", ""],
    ["https://x.com/explore/tabs/trending", "https://x.com/home"],
    ["https://twitter.com/home", ""],
    ["https://example.com/shorts/x", ""],
  ];
  for (const [url, want] of redirects) {
    if (kc9kSocialRedirect(on, url) !== want) {
      console.error("FAIL social redirect", url, "got", kc9kSocialRedirect(on, url), "want", want);
      process.exitCode = 1;
    }
  }
  const playlist = [
    ["https://www.youtube.com/watch?v=abc&list=PLabcdefghij12", false],
    ["https://www.youtube.com/watch?v=abc", true],
    ["https://www.youtube.com/watch?v=abc&list=PLother00000000", true],
    ["https://www.youtube.com/playlist?list=PLabcdefghij12", false],
    ["https://www.youtube.com/results?search_query=x", false],
    ["https://example.com/watch?v=abc", false],
  ];
  for (const [url, want] of playlist) {
    if (kc9kPlaylistBlocks(on, url) !== want) {
      console.error("FAIL playlist", url, "want", want);
      process.exitCode = 1;
    }
  }
  // D3: Instagram's Following feed; the query is checked, so no loop.
  const following = [
    ["https://www.instagram.com/", "https://www.instagram.com/?variant=following"],
    ["https://www.instagram.com/?variant=home", "https://www.instagram.com/?variant=following"],
    ["https://www.instagram.com/?variant=following", ""],
    ["https://www.instagram.com/?hl=sv&variant=following", ""],
    ["https://www.instagram.com/direct/inbox/", ""],
    ["https://www.instagram.com/someone/", ""],
    ["https://example.com/", ""],
  ];
  for (const [url, want] of following) {
    if (kc9kSocialRedirect(["instagram:following-only"], url) !== want) {
      console.error("FAIL following-only", url, "got", kc9kSocialRedirect(["instagram:following-only"], url), "want", want);
      process.exitCode = 1;
    }
  }
  if (kc9kPlaylistBlocks(["youtube:no-shorts"], "https://www.youtube.com/watch?v=abc") ||
    !kc9kSocialCss(on, "https://www.youtube.com/watch?v=x").includes("ytd-reel-shelf-renderer") ||
    kc9kSocialCss(on, "https://example.com/") !== "") {
    console.error("FAIL social css or playlist without playlists");
    process.exitCode = 1;
  }
}

// SafeSearch: each engine's strict setting, POST searches moved into the
// address, engines that can't be made strict blocked, nothing else touched.
{
  const cases = [
    ["https://www.google.com/search?q=x", null, "https://www.google.com/search?q=x&safe=active"],
    ["https://www.google.co.uk/search?q=x&safe=off", null, "https://www.google.co.uk/search?q=x&safe=active"],
    ["https://www.google.com/search?q=x&safe=active", null, null],
    ["https://www.google.com/maps", null, null],
    ["https://www.bing.com/images/search?q=x", null, "https://www.bing.com/images/search?q=x&adlt=strict"],
    ["https://duckduckgo.com/", { q: ["x y"] }, "https://safe.duckduckgo.com/?q=x+y&kp=1"],
    ["https://duckduckgo.com/?q=x", null, "https://safe.duckduckgo.com/?q=x&kp=1"],
    ["https://safe.duckduckgo.com/?q=x&kp=1", { q: ["x"] }, null],
    ["https://html.duckduckgo.com/html/", { q: ["x"] }, "https://html.duckduckgo.com/html/?q=x&kp=1"],
    ["https://noai.duckduckgo.com/?q=x&kp=-2", null, "https://noai.duckduckgo.com/?q=x&kp=1"],
    ["https://search.brave.com/search?q=x", null, "https://search.brave.com/search?q=x&safesearch=strict"],
    ["https://search.yahoo.com/search?p=x", null, "https://search.yahoo.com/search?p=x&vm=r"],
    ["https://search.disroot.org/search", { q: ["x"] }, "https://search.disroot.org/search?q=x&safesearch=2"],
    ["https://example.com/search?q=x", null, null],
    ["about:blank", null, null],
  ];
  for (const [url, form, want] of cases) {
    const got = kc9kSafeSearch(url, form);
    const redirect = got && got.redirect ? got.redirect : null;
    if (redirect !== want || (got && got.block)) {
      console.error("FAIL safesearch", url, "got", JSON.stringify(got), "want", want);
      process.exitCode = 1;
    }
  }
  for (const url of ["https://www.startpage.com/sp/search", "https://www.mojeek.com/search?q=x",
    "https://www.ecosia.org/search?q=x", "https://yandex.ru/search/?text=x", "https://marginalia-search.com/search"]) {
    const got = kc9kSafeSearch(url, null);
    if (!got || !got.block) {
      console.error("FAIL safesearch should block", url, JSON.stringify(got));
      process.exitCode = 1;
    }
  }
  // §6 2026-11-18: each engine's SafeSearch on its own. Brave, Yahoo,
  // SearXNG and the blocked engines go with Google's, Bing's or DuckDuckGo's.
  const engineCases = [
    [["google"], "https://www.google.com/search?q=x", "redirect"],
    [["google"], "https://www.bing.com/search?q=x", null],
    [["google"], "https://duckduckgo.com/?q=x", null],
    [["google"], "https://search.brave.com/search?q=x", "redirect"],
    [["google"], "https://www.startpage.com/sp/search", "block"],
    [["bing"], "https://www.bing.com/search?q=x", "redirect"],
    [["bing"], "https://www.google.com/search?q=x", null],
    [["duckduckgo"], "https://duckduckgo.com/?q=x", "redirect"],
    [["youtube"], "https://www.google.com/search?q=x", null],
    [["youtube"], "https://www.startpage.com/sp/search", null],
    [["youtube"], "https://search.yahoo.com/search?p=x", null],
    [[], "https://www.google.com/search?q=x", null],
  ];
  for (const [engines, url, want] of engineCases) {
    const got = kc9kSafeSearch(url, null, engines);
    const what = got ? (got.block ? "block" : "redirect") : null;
    if (what !== want) {
      console.error("FAIL safesearch engines", JSON.stringify(engines), url, "got", JSON.stringify(got), "want", want);
      process.exitCode = 1;
    }
  }
  if (!kc9kSafeSearchEngine(undefined, "youtube") || kc9kSafeSearchEngine(["google"], "youtube")) {
    console.error("FAIL safesearch: YouTube's Restricted Mode follows its own setting");
    process.exitCode = 1;
  }
}

// §3.12 word recording: a page's words, counted.
{
  const words = kc9kPageWords("The Integral, the integral's DON’T 42 x a-b 2nd -dash-", 3);
  const want = { the: 2, "2nd": 1, "a-b": 1 };
  if (JSON.stringify(words) !== JSON.stringify(want)) {
    console.error("FAIL page words", JSON.stringify(words));
    process.exitCode = 1;
  }
  const all = kc9kPageWords("Ångström ångström ok 12 x");
  if (all["ångström"] !== 2 || all.ok !== 1 || "12" in all || "x" in all) {
    console.error("FAIL page words (unicode)", JSON.stringify(all));
    process.exitCode = 1;
  }
}

// §3.9 ad trigger: a page loading a listed ad network matches, with every
// action; subdomains count; address exceptions spare the page.
{
  const compiled = kc9kCompileLists([
    { id: 7, block: "b", name: "Ad networks", url: [], title: [], text: [], ads: ["criteo.com"],
      actions: [{ action: "block", distinct: 1, hits: 1 }], except: { url: ["safe.example"] } },
    { id: 8, block: "b", name: "Other", url: ["x.example"], title: [], text: [],
      actions: [{ action: "block" }], except: {} },
  ]);
  const hit = kc9kAdMatches(compiled, "syndication.criteo.com", "https://tube.example/v/1");
  if (hit.length !== 1 || hit[0].list.id !== 7 || hit[0].actions[0].action !== "block") {
    console.error("FAIL ad trigger match", JSON.stringify(hit.map((m) => m.list.id)));
    process.exitCode = 1;
  }
  if (kc9kAdMatches(compiled, "notcriteo.com", "https://tube.example/").length !== 0 ||
    kc9kAdMatches(compiled, "ads.criteo.com", "https://safe.example/page").length !== 0) {
    console.error("FAIL ad trigger: lookalike host or excepted page matched");
    process.exitCode = 1;
  }
}

// §3.1 file URL entries: local files are judged only while the rules say so
// (tamper "allow file:// blocking": file_pages), by a list's file entries,
// its terms, and the block's file exceptions (file://* by default spares all).
{
  const lists = (filePages, exceptFiles) => kc9kCompileLists([{
    id: 20, block: "b", name: "Files", url: ["*.*"], title: [], text: ["casino"],
    files: ["file:///home/u/games/*", "file:///home/u/notes/plan.html"], file_pages: filePages,
    actions: [{ action: "block", distinct: 1, hits: 1 }], except: { url: [], title: [], text: [], files: exceptFiles },
  }]);
  const acts = (compiled, url, text) => kc9kListMatches(compiled, { url, title: "", text: text || "" }).length > 0;
  const on = lists(true, ["file:///home/u/games/allowed/*"]);
  const cases = [
    [on, "file:///home/u/games/poker.html", "", true, "a file in a blocked folder"],
    [on, "file:///home/u/games/sub/x.html", "", true, "deeper in the folder"],
    [on, "file:///home/u/games/allowed/x.html", "", false, "spared by a file exception"],
    [on, "file:///home/u/notes/plan.html", "", true, "one blocked file"],
    [on, "file:///home/u/notes/plan.html/", "", true, "the same file with a slash"],
    [on, "file:///home/u/notes/other.html", "", false, "another file: *.* is the web only"],
    [on, "file:///home/u/notes/other.html", "play casino here", true, "a local page by its text"],
    [on, "file:///home/u/games%20x/a.html", "", false, "a folder that only starts the same"],
    [on, "file:///home/U/games/a.html", "", false, "paths are case-sensitive"],
    [lists(false, []), "file:///home/u/games/poker.html", "play casino", false, "file blocking off: never judged"],
    [lists(true, ["file://*"]), "file:///home/u/games/poker.html", "play casino", false, "file://* spares every file"],
    [on, "https://example.com/", "", true, "web pages as before"],
  ];
  for (const [compiled, url, text, want, what] of cases) {
    if (acts(compiled, url, text) !== want) {
      console.error("FAIL file pages: " + what + " (" + url + ")");
      process.exitCode = 1;
    }
  }
  if (!kc9kJudgedAddress(on, "file:///x") || kc9kJudgedAddress(lists(false, []), "file:///x") ||
    !kc9kJudgedAddress([], "https://a.example/") || kc9kJudgedAddress(on, "about:blank")) {
    console.error("FAIL kc9kJudgedAddress");
    process.exitCode = 1;
  }
  if (kc9kFilePaths(["file://home/x", "file:///a/*/b", "https://x.example", "file:///ok/*"]).length !== 1) {
    console.error("FAIL kc9kFilePaths keeps only absolute paths with * at the end");
    process.exitCode = 1;
  }
}

// §3.9 ad trigger, edge cases: the host as requests give it (capitals, a
// final dot), test mode, a list without actions, URL-term exceptions, and
// lists whose block has exceptions by title or text, which the page itself
// judges (kc9kAdsByPage, page.adHosts).
{
  const make = (extra, except) => kc9kCompileLists([Object.assign({
    id: 30, block: "b", name: "Ads", url: [], title: [], text: [], ads: ["Criteo.com"],
    actions: [{ action: "block", distinct: 1, hits: 1 }],
    except: Object.assign({ url: [], title: [], text: [] }, except || {}),
  }, extra || {})]);
  const ads = make();
  const n = (compiled, host, page) => kc9kAdMatches(compiled, host, page).length;
  const cases = [
    [n(ads, "ADS.CRITEO.COM.", "https://tube.example/"), 1, "capitals and a final dot"],
    [n(ads, "criteo.com", "https://tube.example/"), 1, "the network itself"],
    [n(ads, "", "https://tube.example/"), 0, "no host"],
    [n(ads, "criteo.com.evil.example", "https://tube.example/"), 0, "the name inside another domain"],
    [n(ads, "criteo.com", ""), 1, "no page address: no exception to check"],
    [n(make({ test: true }), "criteo.com", "https://tube.example/"), 0, "test mode doesn't run"],
    [n(make({ actions: [] }), "criteo.com", "https://tube.example/"), 0, "a list without actions"],
    [n(make({}, { url_terms: ["school"] }), "criteo.com", "https://news.example/school-trip"), 0, "a URL-term exception spares the page"],
    [n(make({}, { url_terms: ["school"] }), "criteo.com", "https://news.example/sports"), 1, "and only its pages"],
    [n(make({}, { text: ["homework"] }), "criteo.com", "https://news.example/"), 0, "a text exception: left to the page"],
    [n(make({}, { title: ["Homework"] }), "criteo.com", "https://news.example/"), 0, "a title exception: left to the page"],
    [n(kc9kCompileLists([{ id: 31, block: "b", name: "None", url: ["x.example"], title: [], text: [],
      actions: [{ action: "block" }], except: {} }]), "criteo.com", "https://tube.example/"), 0, "a list without ads"],
  ];
  for (const [got, want, what] of cases) {
    if (got !== want) {
      console.error("FAIL ad trigger: " + what + ": " + got + ", want " + want);
      process.exitCode = 1;
    }
  }
  // The page judges a list with title/text exceptions: its ad hosts match
  // unless an exception spares the page; other lists ignore page.adHosts
  // (the background has them).
  const byPage = make({}, { text: ["homework"] });
  const page = (text, adHosts) => kc9kListMatches(byPage, { url: "https://news.example/", title: "", text, adHosts }).length;
  if (page("today's news", ["cdn.criteo.com"]) !== 1 || page("homework help", ["cdn.criteo.com"]) !== 0 ||
    page("today's news", ["cdn.other.example"]) !== 0 || page("today's news", undefined) !== 0 ||
    kc9kListMatches(ads, { url: "https://news.example/", title: "", text: "x", adHosts: ["criteo.com"] }).length !== 0) {
    console.error("FAIL ad trigger judged with the page");
    process.exitCode = 1;
  }
}

// Principle 9: a long text is folded a piece at a time (kc9kFoldSteps), the
// same as folding it whole, pieces never parting a letter from its marks.
{
  const text = ("Café naïve ΡΟΚΕR p​orn été ".repeat(4000)) + "end";
  const steps = kc9kFoldSteps(text);
  let r;
  let n = 0;
  while (!(r = steps.next()).done) {
    n++;
  }
  if (n < 2 || r.value !== kc9kFold(text) || kc9kFoldCached(text) !== r.value) {
    console.error("FAIL kc9kFoldSteps: " + n + " pieces, same as whole: " + (r.value === kc9kFold(text)));
    process.exitCode = 1;
  }
  const short = kc9kFoldSteps("Short Ünïcode");
  if (short.next().value !== "short unicode") {
    console.error("FAIL kc9kFoldSteps on a short text");
    process.exitCode = 1;
  }
}
