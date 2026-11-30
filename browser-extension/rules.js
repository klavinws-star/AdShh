/* Explicit, conservative ad evidence only. No account data or network calls. */
const AdShhRules = (() => {
  const labels = /^(advertisement|advertising|ad|reklam|reklama|реклама|объявление|anzeige|werbung|publicité|publicidad|pubblicità|advertentie|anúncio|広告|广告|광고)(?:\s*[:–—-]\s*.*)?$/iu;
  function spotifyURL(url) {
    try { return new URL(url).origin === 'https://open.spotify.com'; } catch { return false; }
  }
  function classify({present, adTitle, labelValues, trackLink}) {
    if (!present) return 'unknown';
    if (adTitle) return 'ad';
    if (!trackLink && labelValues.some(x => labels.test(String(x).trim()))) return 'ad';
    return trackLink ? 'music' : 'unknown';
  }
  // Unknown is a short transition, not proof that music has returned.
  // The caller must keep the original gap start for repeated unknown reports.
  function effectiveState(state, gapStart, now) {
    if (state !== 'unknown') return state;
    return Number.isFinite(gapStart) && now >= gapStart && now-gapStart < 2000 ? 'ad' : 'unknown';
  }
  function transition(prior, raw, now, end) {
    const gapStart = raw === 'unknown' && !end ? (prior?.raw === 'ad' ? now : prior?.gapStart ?? null) : null;
    return {raw, state: effectiveState(raw, gapStart, now), at: now, gapStart};
  }
  function decide(tab, state, enabled, extensionId, holdOnly = false) {
    const info = tab && tab.mutedInfo;
    if (!info) return null;
    const owned = info.muted && info.reason === 'extension' && info.extensionId === extensionId;
    if (owned && (!enabled || !spotifyURL(tab.url) || state !== 'ad')) return false;
    if (enabled && spotifyURL(tab.url) && state === 'ad' && !holdOnly && !info.muted) return true;
    return null;
  }
  return {spotifyURL, classify, effectiveState, transition, decide};
})();
if (typeof module !== 'undefined') module.exports = AdShhRules;
