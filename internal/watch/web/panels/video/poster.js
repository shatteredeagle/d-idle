// The last picture of the game video, kept across page switches (docs/watch-screen.md, "Video resumes"). Every page of the
// dashboard is its own page load, so leaving the Live page closes the stream and coming back used to show an empty box until
// the first new part arrived. The panel saves its newest picture when the page is left and paints it again at once on the next
// mount, dimmed until the first live picture replaces it. It is a convenience: any storage failure means no poster.
export const POSTER_KEY = 'd2video.poster';
export const POSTER_MAX_AGE = 5 * 60 * 1000; // an older picture would pass for the present: shown empty instead
export const POSTER_MAX_LEN = 400000;        // characters of data URL; a bigger picture is not worth a storage write

export function bytesToDataUrl(bytes, type) {
  let s = '';
  for (let i = 0; i < bytes.length; i += 8192) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 8192));
  return 'data:' + (type || 'image/jpeg') + ';base64,' + btoa(s);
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
