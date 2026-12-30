'use client';

import React, { useEffect, useState } from 'react';
import { Play, X } from 'lucide-react';
import { ParsedProductVideo, parseProductVideos } from '../../lib/product-videos';

interface ProductVideoGalleryProps {
  videoUrls?: string[] | null;
  legacyVideoUrl?: string | null;
  videoMuted?: boolean;
}

export const ProductVideoGallery: React.FC<ProductVideoGalleryProps> = ({
  videoUrls,
  legacyVideoUrl,
  videoMuted = true,
}) => {
  const videos = parseProductVideos(videoUrls, legacyVideoUrl, videoMuted);
  const [activeVideo, setActiveVideo] = useState<ParsedProductVideo | null>(null);

  const openVideo = (video: ParsedProductVideo) => {
    window.dispatchEvent(new CustomEvent('ecom-video-play'));
    setActiveVideo(video);
  };

  const closeVideo = () => {
    setActiveVideo(null);
    window.dispatchEvent(new CustomEvent('ecom-video-close'));
  };

  useEffect(() => {
    if (!activeVideo) return;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        closeVideo();
      }
    };
    window.addEventListener('keydown', onKeyDown);

    return () => {
      document.body.style.overflow = prevOverflow;
      window.removeEventListener('keydown', onKeyDown);
      window.dispatchEvent(new CustomEvent('ecom-video-close'));
    };
  }, [activeVideo]);

  if (videos.length === 0) return null;

  const allShorts = videos.every((v) => v.isShort);
  const cardAspect = allShorts ? '9 / 16' : '16 / 9';

  return (
    <div style={{ marginTop: '14px' }}>
      <div
        style={{
          fontSize: '0.72rem',
          fontWeight: 700,
          textTransform: 'uppercase',
          letterSpacing: '0.06em',
          marginBottom: '8px',
          opacity: 0.75,
        }}
      >
        {videos.length === 1 ? 'Product Video' : 'Product Videos'}
      </div>

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(3, minmax(0, 1fr))',
          gap: '8px',
        }}
      >
        {videos.map((v) => (
          <button
            key={v.id}
            type="button"
            onClick={() => openVideo(v)}
            aria-label={`Play ${v.kind === 'youtube' ? 'YouTube' : 'product'} video`}
            style={{
              position: 'relative',
              width: '100%',
              aspectRatio: cardAspect,
              borderRadius: '8px',
              overflow: 'hidden',
              border: '1px solid rgba(0,0,0,0.12)',
              padding: 0,
              cursor: 'pointer',
              background: '#0f172a',
            }}
          >
            {v.kind === 'youtube' && v.thumbnailUrl ? (
              <img
                src={v.thumbnailUrl}
                alt="Video thumbnail"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
            ) : (
              <video
                src={v.originalUrl}
                preload="metadata"
                muted
                playsInline
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block', pointerEvents: 'none' }}
              />
            )}
            <span
              style={{
                position: 'absolute',
                inset: 0,
                background: 'rgba(0,0,0,0.28)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <span
                style={{
                  width: '36px',
                  height: '36px',
                  borderRadius: '999px',
                  background: 'rgba(255,255,255,0.92)',
                  color: '#0f172a',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                }}
              >
                <Play size={16} fill="currentColor" style={{ marginLeft: '2px' }} />
              </span>
            </span>
          </button>
        ))}
      </div>

      {activeVideo && (
        <div
          role="dialog"
          aria-modal="true"
          onClick={closeVideo}
          style={{
            position: 'fixed',
            inset: 0,
            zIndex: 9999,
            background: 'rgba(0,0,0,0.82)',
            backdropFilter: 'blur(8px)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            padding: '20px',
          }}
        >
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              closeVideo();
            }}
            aria-label="Close video player"
            style={{
              position: 'fixed',
              top: '18px',
              right: '18px',
              zIndex: 10000,
              width: '40px',
              height: '40px',
              borderRadius: '999px',
              border: '1px solid rgba(255,255,255,0.35)',
              background: 'rgba(15,23,42,0.85)',
              color: '#ffffff',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              cursor: 'pointer',
            }}
          >
            <X size={20} />
          </button>

          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              width: activeVideo.isShort ? 'min(380px, 92vw)' : 'min(920px, 94vw)',
              maxHeight: '84vh',
              aspectRatio: activeVideo.isShort ? '9 / 16' : '16 / 9',
              background: '#000000',
              borderRadius: '10px',
              overflow: 'hidden',
              boxShadow: '0 24px 60px rgba(0,0,0,0.5)',
            }}
          >
            {activeVideo.kind === 'youtube' && activeVideo.embedUrl ? (
              <iframe
                src={activeVideo.embedUrl}
                title="Product video player"
                allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
                allowFullScreen
                style={{ width: '100%', height: '100%', border: 0 }}
              />
            ) : (
              <video
                src={activeVideo.originalUrl}
                controls
                autoPlay
                playsInline
                muted={videoMuted}
                style={{ width: '100%', height: '100%', objectFit: 'contain' }}
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
};
