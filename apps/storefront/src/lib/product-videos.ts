export interface ParsedProductVideo {
  id: string;
  originalUrl: string;
  kind: 'youtube' | 'direct';
  youtubeId?: string;
  isShort: boolean;
  thumbnailUrl?: string;
  embedUrl?: string;
}

const DIRECT_VIDEO_EXT = /\.(mp4|webm|mov|m4v|ogg)(\?|#|$)/i;

export function extractYouTubeId(rawUrl: string): { id: string; isShort: boolean } | null {
  try {
    const parsed = new URL(rawUrl.trim());
    const host = parsed.hostname.replace(/^www\./, '').toLowerCase();
    if (host === 'youtu.be') {
      const id = parsed.pathname.split('/').filter(Boolean)[0];
      return id ? { id, isShort: false } : null;
    }
    if (host === 'youtube.com' || host === 'm.youtube.com') {
      const parts = parsed.pathname.split('/').filter(Boolean);
      if (parsed.pathname === '/watch') {
        const id = parsed.searchParams.get('v');
        return id ? { id, isShort: false } : null;
      }
      if (parts[0] === 'shorts' && parts[1]) {
        return { id: parts[1], isShort: true };
      }
      if ((parts[0] === 'embed' || parts[0] === 'live') && parts[1]) {
        return { id: parts[1], isShort: false };
      }
    }
  } catch {
    return null;
  }
  return null;
}

export function parseProductVideos(
  videoUrls?: string[] | null,
  legacySingle?: string | null,
  muted = true
): ParsedProductVideo[] {
  const source =
    Array.isArray(videoUrls) && videoUrls.length > 0
      ? videoUrls
      : legacySingle && legacySingle.trim()
        ? [legacySingle.trim()]
        : [];

  const seen = new Set<string>();
  const out: ParsedProductVideo[] = [];

  for (const raw of source) {
    const url = (raw || '').trim();
    if (!url || seen.has(url)) continue;

    const yt = extractYouTubeId(url);
    if (yt) {
      seen.add(url);
      out.push({
        id: `yt-${yt.id}`,
        originalUrl: url,
        kind: 'youtube',
        youtubeId: yt.id,
        isShort: yt.isShort,
        thumbnailUrl: `https://img.youtube.com/vi/${yt.id}/hqdefault.jpg`,
        embedUrl: `https://www.youtube.com/embed/${yt.id}?autoplay=1&rel=0&enablejsapi=1${muted ? '&mute=1' : ''}`,
      });
      continue;
    }

    if (DIRECT_VIDEO_EXT.test(url)) {
      seen.add(url);
      out.push({
        id: `mp4-${out.length}`,
        originalUrl: url,
        kind: 'direct',
        isShort: false,
      });
    }
  }

  return out;
}
