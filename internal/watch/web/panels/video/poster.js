// The last picture of the game video, kept across page switches (docs/watch-screen.md, "Video resumes"). Every page of the
// dashboard is its own page load, so leaving the Live page closes the stream and coming back used to show an empty box until
// the first new part arrived. The panel saves its newest picture when the page is left and paints it again at once on the next
// mount, dimmed until the first live picture replaces it. It is a convenience: any storage failure means no poster.
export const POSTER_KEY = 'd2video.poster';
export const POSTER_MAX_AGE = 12 * 3600 * 1000; // an older picture is shown empty instead; a stay of minutes on the Vault is normal, and it is dimmed anyway
export const POSTER_MAX_LEN = 720000;           // characters of data URL (a 512 KiB part is about 700000); a bigger picture is not worth a storage write
export const SAVE_EVERY = 3000;                 // ms between saves while the picture is live: a page left without pagehide (crash, discard, new tab) still has one

export function bytesToDataUrl(bytes, type) {
  let s = '';
  for (let i = 0; i < bytes.length; i += 8192) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 8192));
  return 'data:' + (type || 'image/jpeg') + ';base64,' + btoa(s);
}

// posterStore joins the two browser stores: localStorage is shared by every tab and window (a Live page opened in a NEW tab has an
// empty sessionStorage), sessionStorage is the fallback where localStorage is blocked. Writes go to both, reads take the newer.
export function posterStore(win) {
  const ok = (s) => { try { return s && typeof s.getItem === 'function' ? s : null; } catch (e) { return null; } };
  const stores = [ok(win && win.localStorage), ok(win && win.sessionStorage)].filter(Boolean);
  if (!stores.length) return null;
  return {
    setItem(k, v) { let any = false; for (const s of stores) { try { s.setItem(k, v); any = true; } catch (e) { /* quota or denied */ } } if (!any) throw new Error('no storage'); },
    getItem(k) {
      let best = null, at = -1;
      for (const s of stores) { try { const v = s.getItem(k); const t = v ? JSON.parse(v).at : -1; if (v && t > at) { best = v; at = t; } } catch (e) { /* skip */ } }
      return best;
    },
  };
}

// store is a Storage-like object (sessionStorage in the page); null when unavailable.
export function savePoster(store, url, now) {
  if (!store || !url || url.length > POSTER_MAX_LEN) return false;
  try { store.setItem(POSTER_KEY, JSON.stringify({ at: now, url })); return true; } catch (e) { return false; }
}

export function readPoster(store, now) {
  if (!store) return '';
  try {
    const j = JSON.parse(store.getItem(POSTER_KEY) || 'null');
    if (!j || typeof j.url !== 'string' || !/^data:image\/(jpeg|png);base64,/.test(j.url)) return '';
    if (!(now - j.at >= 0 && now - j.at <= POSTER_MAX_AGE)) return '';
    return j.url;
  } catch (e) { return ''; }
}
