package org.kc9k.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LockTest {
    private val now = 1_000_000L
    private val boot = 7

    @Test fun zeroIsUnlocked() = assertFalse(SettingLock().inForce(now, boot))

    @Test fun eachKindHolds() {
        assertTrue(SettingLock(until = now + 1).inForce(now, boot))
        assertFalse(SettingLock(until = now).inForce(now, boot))
        assertTrue(SettingLock(chars = 10).inForce(now, boot))
        assertTrue(SettingLock(passwordHash = "x").inForce(now, boot))
        assertTrue(SettingLock(restartBoot = boot).inForce(now, boot))
        assertFalse(SettingLock(restartBoot = boot - 1).inForce(now, boot))
    }

    @Test fun onlyStrengthens() {
        val cur = SettingLock(until = now + 100, chars = 300, passwordHash = "h")
        assertNotNull(SettingLock.strengthen(cur, SettingLock(until = now + 50), now, boot).error)
        assertNotNull(SettingLock.strengthen(cur, SettingLock(chars = 100), now, boot).error)
        assertNotNull(SettingLock.strengthen(cur, SettingLock(passwordHash = "other"), now, boot).error)
        val longer = SettingLock.strengthen(cur, SettingLock(until = now + 200, chars = 400), now, boot)
        assertNull(longer.error)
        assertEquals(now + 200, longer.lock.until)
        assertEquals(400, longer.lock.chars)
        assertEquals("h", longer.lock.passwordHash)
        val restart = SettingLock.strengthen(SettingLock(), SettingLock(restartBoot = boot), now, boot)
        assertTrue(restart.lock.restartLocked(boot))
    }

    @Test fun expiredLocksDrop() {
        val r = SettingLock.strengthen(SettingLock(until = now - 1, restartBoot = boot - 1), SettingLock(chars = 10), now, boot)
        assertEquals(SettingLock(chars = 10), r.lock)
    }

    @Test fun unlockOnlyChallengeAndPassword() {
        assertNotNull(SettingLock(until = now + 1, chars = 10).refuseUnlock(now, boot))
        assertNotNull(SettingLock(restartBoot = boot, passwordHash = "x").refuseUnlock(now, boot))
        assertNull(SettingLock(chars = 10).refuseUnlock(now, boot))
        assertNotNull(SettingLock().refuseUnlock(now, boot))
    }

    @Test fun passwords() {
        val h = Passwords.hash("correct horse")
        assertTrue(Passwords.check(h, "correct horse"))
        assertFalse(Passwords.check(h, "wrong"))
        assertFalse(Passwords.check("garbage", "x"))
    }
}

class ChallengeTest {
    @Test fun generated() {
        val c = Challenge.generate(5000)
        assertEquals(5000, c.length)
        assertFalse(c.contains(' '))
        val letters = c.count { it.isLetter() }
        assertTrue("letters $letters", letters in 2700..3300)
    }

    @Test fun accuracy() {
        val c = "a".repeat(100)
        assertTrue(Challenge.passed(c, "a".repeat(98) + "bb"))
        assertFalse(Challenge.passed(c, "a".repeat(97) + "bbb"))
        assertFalse(Challenge.passed(c, ""))
        assertEquals(3, Challenge.editDistance("kitten", "sitting"))
    }

    /** R-LOCK-5: only characters typed one by one count. */
    @Test fun typedOneByOne() {
        assertTrue(Challenge.typedOneByOne("", "a"))
        assertTrue(Challenge.typedOneByOne("abc", "abcd"))
        assertTrue(Challenge.typedOneByOne("abc", "aXbc"))
        assertTrue(Challenge.typedOneByOne("abcd", "abc"))
        assertTrue(Challenge.typedOneByOne("abcd", "ad"))
        assertTrue(Challenge.typedOneByOne("abcd", ""))
        assertFalse("paste", Challenge.typedOneByOne("abc", "abcde"))
        assertFalse("paste", Challenge.typedOneByOne("", "xy"))
        assertFalse("suggestion replaces a word", Challenge.typedOneByOne("ab cde", "ab cdf"))
        assertFalse("suggestion lengthens a word", Challenge.typedOneByOne("ab cd", "ab cdef "))
        assertFalse("swipe", Challenge.typedOneByOne("ab", "ab word"))
        assertFalse("replaced by one longer", Challenge.typedOneByOne("abc", "xyzw"))
        assertFalse("removed and changed", Challenge.typedOneByOne("abcd", "xd"))
    }
}

class EntriesTest {
    @Test fun normalize() {
        assertEquals("reddit.com", Entries.normalize("https://www.Reddit.com/"))
        assertEquals("reddit.com", Entries.normalize("reddit.com"))
        assertEquals("reddit.com/r/funny", Entries.normalize("reddit.com/r/funny"))
        assertEquals("*casino*", Entries.normalize("*casino*"))
        assertEquals("*.*", Entries.normalize("*.*"))
        assertEquals("*.zzz", Entries.normalize("*.zzz"))
        assertNull(Entries.normalize("*./"))
        assertEquals("true name", Entries.normalize("  true   name "))
        assertNull(Entries.normalize("- -"))
        assertNull(Entries.normalize(""))
        assertEquals(listOf("a.com", "b.com", "c.com"), Entries.split("a.com\nb.com, c.com "))
        // Owner 2026-12-16: words with spaces are one entry, never split.
        assertEquals(listOf("true name", "x.com"), Entries.split("true name\nx.com"))
        assertEquals(listOf("a.com", "b.com"), Entries.split("a.com b.com"))
        assertTrue(Entries.isAddress("reddit.com") && Entries.isAddress("*casino*") && !Entries.isAddress("true name"))
    }
}

class RulesTest {
    @Test fun daemonFormat() {
        val json = Rules.json(listOf("reddit.com", "a\"b"), listOf("reddit.com/r/x"), true, true, false)
        assertTrue(json, json.contains("\"lists\":[{\"id\":1,\"block\":\"phone\",\"name\":\"Blocked\",\"url\":[\"reddit.com\"],\"url_terms\":[\"a\\\"b\"]"))
        assertTrue(json.contains("\"actions\":[{\"action\":\"block\",\"distinct\":1,\"hits\":1}]"))
        assertTrue(json.contains("\"except\":{\"url\":[\"reddit.com/r/x\"],\"url_terms\":[],\"title\":[],\"text\":[]}"))
        assertTrue(json.contains("\"embedded_off\":true"))
        assertTrue(json.contains("\"safesearch\":true"))
        assertTrue(json.contains("\"web_only\":false"))
        assertTrue(Rules.json(listOf("x.com"), emptyList(), false, false, false).contains("\"lists\":[]"))
    }

    @Test fun required() {
        assertFalse(Rules.extensionRequired(emptyList(), true, false, false))
        assertFalse(Rules.extensionRequired(listOf("x.com"), false, false, false))
        assertTrue(Rules.extensionRequired(listOf("x.com"), true, false, false))
        assertTrue(Rules.extensionRequired(emptyList(), false, true, false))
        assertTrue(Rules.extensionRequired(emptyList(), false, false, true))
    }

    @Test fun versions() {
        assertTrue(compareVersions("1.15.0", "1.9.2") > 0)
        assertEquals(0, compareVersions("1.15", "1.15.0"))
        assertTrue(compareVersions("1.14.0", "1.15.0") < 0)
    }
}

class ExtensionGuardTest {
    private val g = ExtensionGuard

    @Test fun problems() {
        val now = 100_000L
        assertEquals(ExtensionGuard.Problem.NEVER, g.problem(null, now, "1.15.0"))
        assertEquals(ExtensionGuard.Problem.STALE, g.problem(CheckIn(now - 20_000, "1.15.0", true), now, "1.15.0"))
        assertEquals(ExtensionGuard.Problem.OLD, g.problem(CheckIn(now, "1.14.0", true), now, "1.15.0"))
        assertEquals(ExtensionGuard.Problem.NO_PRIVATE, g.problem(CheckIn(now, "1.15.0", false), now, "1.15.0"))
        assertEquals(ExtensionGuard.Problem.NONE, g.problem(CheckIn(now - 3_000, "1.15.0", true), now, "1.15.0"))
    }

    @Test fun graceThenPause() {
        var s = ExtensionGuard.State()
        var t = 0L
        // In front without the extension: a minute of grace, then paused.
        repeat(11) {
            t += 5_000
            val step = g.step(s, t, 5_000, required = true, usageAccess = true, foreground = true, good = false)
            assertFalse("paused early at $t", step.pause); s = step.state
        }
        t += 5_000
        var step = g.step(s, t, 5_000, true, true, true, false)
        assertTrue(step.pause); s = step.state
        // Stays paused, in front or not, for the pause.
        step = g.step(s, t + g.PAUSE_MS - 1, 5_000, true, true, false, false)
        assertTrue(step.pause); s = step.state
        // Then free again, with a fresh minute.
        step = g.step(s, t + g.PAUSE_MS, 5_000, true, true, false, false)
        assertFalse(step.pause)
        assertEquals(0L, step.state.unchecked)
    }

    @Test fun goodCheckInResets() {
        val s = ExtensionGuard.State(unchecked = 55_000)
        val step = g.step(s, 1, 5_000, true, true, true, good = true)
        assertFalse(step.pause)
        assertEquals(ExtensionGuard.State(checkedIn = true, goodSince = 1), step.state)
    }

    @Test fun shortGraceAndDoublingPauses() {
        // Checked in once: switching the extension off gives only a few seconds.
        var s = g.step(ExtensionGuard.State(), 1_000, 5_000, true, true, true, good = true).state
        var t = 2_000L
        var step = g.step(s, t, 5_000, true, true, true, false)
        assertTrue("short grace", step.pause)
        assertEquals(t + g.PAUSE_MS, step.state.pausedUntil)
        // Each pause doubles, up to an hour.
        val lengths = mutableListOf<Long>()
        s = step.state
        repeat(7) {
            t = s.pausedUntil
            step = g.step(s, t, 5_000, true, true, true, false)
            lengths += step.state.pausedUntil - t; s = step.state
        }
        assertEquals(listOf(4L, 8L, 16L, 32L, 60L, 60L, 60L).map { it * 60_000L }, lengths)
        // A calm run of ten minutes starts the doubling over.
        t = s.pausedUntil
        s = g.step(s, t, 5_000, true, true, true, good = true).state
        s = g.step(s, t + g.CALM_MS, 5_000, true, true, true, good = true).state
        assertEquals(0, s.pauses)
        step = g.step(s, t + g.CALM_MS + 1, 5_000, true, true, true, false)
        assertEquals(g.PAUSE_MS, step.state.pausedUntil - (t + g.CALM_MS + 1))
    }

    @Test fun background() {
        val step = g.step(ExtensionGuard.State(unchecked = 30_000), 1, 5_000, true, true, foreground = false, good = false)
        assertFalse(step.pause)
        assertEquals(30_000L, step.state.unchecked)
    }

    @Test fun failsClosedWithoutUsageAccess() =
        assertTrue(g.step(ExtensionGuard.State(), 1, 5_000, true, usageAccess = false, foreground = false, good = false).pause)

    @Test fun notRequired() =
        assertFalse(g.step(ExtensionGuard.State(pausedUntil = 999), 1, 5_000, required = false, usageAccess = false, foreground = true, good = false).pause)
}

class ListFileTest {
    @Test fun roundTrip() {
        val text = ListFile.format("Blocked", listOf("reddit.com", "*casino*"))
        assertTrue(text.startsWith("# KC9K phone: Blocked\n# kc9k cluster, looks at: url\n"))
        assertEquals(listOf("reddit.com", "*casino*"), ListFile.parse(text))
    }

    @Test fun desktopExports() {
        // `kc9k list export` (bare lines) and `kc9k cluster export` (header comment), CRLF and a BOM.
        val r = ListFile.read("﻿# kc9k cluster, looks at: url\r\nhttps://www.Reddit.com/\r\n\r\n  x.com  \nnot an address\n- -\nx.com\n")
        assertEquals(listOf("reddit.com", "x.com", "not an address"), r.entries)
        assertEquals(listOf("- -"), r.skipped)
    }

    @Test fun summary() {
        assertEquals("Imported 1 entry into Blocked", ListFile.summary("Blocked", 1, 0, emptyList()))
        assertEquals("Imported 2 entries into Exceptions (3 already there; skipped, not addresses: a b)",
            ListFile.summary("Exceptions", 2, 3, listOf("a", "b")))
    }
}

class PlanTest {
    private val targets = setOf("com.android.settings", "org.example.game", "com.android.documentsui")

    @Test fun pickerLetThrough() {
        val s = Plan.suspend(targets, setOf("com.android.documentsui"), emptyList())
        assertEquals(setOf("com.android.settings", "org.example.game"), s)
    }

    @Test fun nothingOnOnlyIronFoxPause() {
        assertEquals(emptySet<String>(), Plan.suspend(emptySet(), emptySet(), emptyList()))
        assertEquals(setOf("org.ironfoxoss.ironfox"), Plan.suspend(emptySet(), emptySet(), listOf("org.ironfoxoss.ironfox")))
        // Unsupported browsers: paused, but never IronFox, the picker or an essential.
        assertEquals(setOf("com.android.chrome"), Plan.suspend(emptySet(), setOf("com.android.documentsui"), emptyList(),
            setOf("com.android.chrome", "org.ironfoxoss.ironfox", "com.android.documentsui", "launcher"), setOf("launcher")))
    }
}
