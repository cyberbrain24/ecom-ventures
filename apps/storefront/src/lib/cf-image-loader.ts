import type { ImageLoaderProps } from 'next/image';

/**
 * Optional Cloudflare Image Transformations loader.
 * Enable by setting NEXT_PUBLIC_CF_IMAGE_RESIZING=true once Image Transformations
 * are active on your Cloudflare R2 custom domain zone.
 */
export default function cloudflareImageLoader({ src, width, quality }: ImageLoaderProps): string {
  const enabled = process.env.NEXT_PUBLIC_CF_IMAGE_RESIZING === 'true';
  if (!enabled || !src.startsWith('http')) {
    return src;
  }

  const params = [`width=${width}`, `quality=${quality ?? 80}`, 'format=auto'];
  return `/cdn-cgi/image/${params.join(',')}/${src}`;
}
