import React, { useState } from 'react';
import { ArtworkTheme, ScenicArtwork } from './ScenicArtwork';

interface SmartImageProps {
  src: string;
  alt: string;
  fallbackGradient: string;
  artworkTheme?: ArtworkTheme;
  className?: string;
}

export const SmartImage: React.FC<SmartImageProps> = ({
  src,
  alt,
  fallbackGradient,
  artworkTheme,
  className = '',
}) => {
  const [failed, setFailed] = useState(false);
  const [loaded, setLoaded] = useState(false);

  const isDataUrl = src.startsWith('data:');

  return (
    <div
      className={`relative overflow-hidden ${className}`}
      style={{ background: fallbackGradient }}
    >
      {/* 始终内置高颜值矢量艺术风景画兜底，离线也像杂志画报 */}
      <div className="absolute inset-0">
        <ScenicArtwork theme={artworkTheme} fallbackGradient={fallbackGradient} />
      </div>

      {/* 如果用户上传了本地照片或外链图加载成功，则平滑淡入覆盖 */}
      {!failed && src && (
        <img
          src={src}
          alt={alt}
          loading="lazy"
          onLoad={() => setLoaded(true)}
          onError={() => setFailed(true)}
          className={`relative z-10 h-full w-full object-cover transition-opacity duration-500 ${
            loaded || isDataUrl ? 'opacity-100' : 'opacity-0'
          }`}
        />
      )}
    </div>
  );
};
