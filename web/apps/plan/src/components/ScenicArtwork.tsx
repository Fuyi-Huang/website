import React from 'react';

export type ArtworkTheme =
  | 'kyoto'
  | 'dali'
  | 'aurora'
  | 'snowpeak'
  | 'istanbul'
  | 'tropical'
  | 'autumn'
  | 'alps'
  | 'starry'
  | 'desert';

interface ScenicArtworkProps {
  theme?: ArtworkTheme;
  fallbackGradient?: string;
}

export const ScenicArtwork: React.FC<ScenicArtworkProps> = ({
  theme = 'dali',
  fallbackGradient,
}) => {
  switch (theme) {
    case 'kyoto':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="kyotoSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#6D2E25" />
              <stop offset="55%" stopColor="#C8633B" />
              <stop offset="100%" stopColor="#F2C285" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#kyotoSky)" />
          <circle cx="430" cy="122" r="56" fill="#FCE5B8" fillOpacity="0.88" />
          <path d="M0 245 Q140 190 290 230 T600 215 L600 360 L0 360 Z" fill="#8C3A2B" fillOpacity="0.65" />
          <path d="M0 278 Q180 232 360 270 T600 250 L600 360 L0 360 Z" fill="#4E1F1A" />
          {/* 五重塔剪影 */}
          <g fill="#2C1311" transform="translate(385, 130)">
            <rect x="27" y="0" width="4" height="22" />
            <polygon points="10,28 48,28 36,18 22,18" />
            <rect x="17" y="28" width="24" height="14" />
            <polygon points="6,48 52,48 40,38 18,38" />
            <rect x="15" y="48" width="28" height="16" />
            <polygon points="2,70 56,70 43,59 15,59" />
            <rect x="13" y="70" width="32" height="20" />
            <polygon points="-2,96 60,96 46,84 12,84" />
            <rect x="10" y="96" width="38" height="45" />
          </g>
          {/* 红叶点缀 */}
          <circle cx="95" cy="90" r="34" fill="#D94E2A" fillOpacity="0.45" />
          <circle cx="135" cy="115" r="24" fill="#E87A3E" fillOpacity="0.5" />
        </svg>
      );

    case 'aurora':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="auroraSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#09161E" />
              <stop offset="60%" stopColor="#14323F" />
              <stop offset="100%" stopColor="#1E4B55" />
            </linearGradient>
            <linearGradient id="auroraRibbon" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stopColor="#3EE8A8" stopOpacity="0.1" />
              <stop offset="45%" stopColor="#52F2B5" stopOpacity="0.72" />
              <stop offset="100%" stopColor="#89E2FF" stopOpacity="0.15" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#auroraSky)" />
          <path d="M-20 135 Q120 45 260 110 T560 55 L610 135 Q450 180 270 150 T-20 195 Z" fill="url(#auroraRibbon)" />
          <path d="M40 95 Q190 25 340 85 T610 30 L610 85 Q450 120 310 100 T40 135 Z" fill="#8BF6CC" fillOpacity="0.28" />
          {/* 繁星 */}
          {[
            [60, 42], [140, 28], [220, 62], [310, 35], [410, 48], [510, 30], [555, 76], [92, 85],
          ].map(([cx, cy], idx) => (
            <circle key={idx} cx={cx} cy={cy} r={idx % 2 === 0 ? 1.8 : 1.2} fill="#E8FFF8" fillOpacity="0.85" />
          ))}
          {/* 冰川山峰 */}
          <polygon points="0,360 110,205 225,275 350,185 480,270 600,210 600,360" fill="#10252E" />
          <polygon points="350,185 385,222 365,228 345,212 325,225" fill="#A9D6DE" fillOpacity="0.45" />
          <rect x="0" y="295" width="600" height="65" fill="#0B1921" />
        </svg>
      );

    case 'snowpeak':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="snowSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#1F3C4E" />
              <stop offset="55%" stopColor="#5C8594" />
              <stop offset="100%" stopColor="#E6C38E" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#snowSky)" />
          <circle cx="470" cy="96" r="34" fill="#FBE6BF" fillOpacity="0.85" />
          {/* 雪峰与日照金山 */}
          <polygon points="0,300 135,155 265,285 0,360" fill="#2A464D" />
          <polygon points="180,320 340,115 510,305" fill="#243D44" />
          <polygon points="340,115 395,188 360,178 338,196 310,175 292,188" fill="#F6D5A1" />
          <polygon points="135,155 168,195 142,190 120,204 106,188" fill="#F4DFB8" fillOpacity="0.85" />
          {/* 牛奶海湖面 */}
          <path d="M0 285 Q210 265 420 288 T600 278 L600 360 L0 360 Z" fill="#2E6F78" />
          <path d="M90 318 Q280 305 460 322" stroke="#9AD6DC" strokeOpacity="0.45" strokeWidth="3" fill="none" />
        </svg>
      );

    case 'istanbul':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="istSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#5C3240" />
              <stop offset="50%" stopColor="#BD6847" />
              <stop offset="100%" stopColor="#F2BE7E" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#istSky)" />
          <circle cx="290" cy="185" r="68" fill="#FCE2AF" fillOpacity="0.82" />
          {/* 清真寺穹顶与宣礼塔 */}
          <g fill="#2E1E28">
            <rect x="0" y="255" width="600" height="105" />
            <path d="M210 255 A80 65 0 0 1 370 255 Z" />
            <path d="M165 255 A35 28 0 0 1 235 255 Z" />
            <path d="M345 255 A35 28 0 0 1 415 255 Z" />
            <rect x="148" y="138" width="9" height="120" />
            <polygon points="148,138 157,138 152.5,116" />
            <rect x="424" y="138" width="9" height="120" />
            <polygon points="424,138 433,138 428.5,116" />
          </g>
          {/* 博斯普鲁斯海峡倒影 */}
          <rect x="0" y="295" width="600" height="65" fill="#233747" />
          <ellipse cx="290" cy="322" rx="75" ry="6" fill="#F2BE7E" fillOpacity="0.35" />
        </svg>
      );

    case 'tropical':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="tropSky" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stopColor="#265447" />
              <stop offset="55%" stopColor="#5B8F6B" />
              <stop offset="100%" stopColor="#E6C782" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#tropSky)" />
          <circle cx="465" cy="95" r="46" fill="#FAF0CA" fillOpacity="0.78" />
          <path d="M0 245 Q170 190 340 235 T600 205 L600 360 L0 360 Z" fill="#1F473B" fillOpacity="0.7" />
          <path d="M0 285 Q220 250 410 290 T600 270 L600 360 L0 360 Z" fill="#16332B" />
          {/* 棕榈叶线条 */}
          <path d="M90 360 Q105 240 135 165" stroke="#102620" strokeWidth="10" fill="none" />
          <path d="M135 165 Q75 145 45 180" stroke="#102620" strokeWidth="7" fill="none" />
          <path d="M135 165 Q185 130 220 165" stroke="#102620" strokeWidth="7" fill="none" />
          <path d="M135 165 Q145 105 185 110" stroke="#102620" strokeWidth="6" fill="none" />
        </svg>
      );

    case 'autumn':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="autSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#3B5B66" />
              <stop offset="55%" stopColor="#C48642" />
              <stop offset="100%" stopColor="#EBC680" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#autSky)" />
          <polygon points="0,260 120,145 250,230 390,130 530,240 600,190 600,360 0,360" fill="#4C4F43" />
          <path d="M0 270 Q180 225 360 268 T600 245 L600 360 L0 360 Z" fill="#9E5625" />
          <path d="M0 305 Q200 275 430 310 T600 290 L600 360 L0 360 Z" fill="#5D3219" />
          {/* 白桦林与小木屋 */}
          {[75, 108, 495, 530].map((x) => (
            <g key={x}>
              <rect x={x} y="190" width="6" height="125" fill="#F2EAD8" />
              <circle cx={x + 3} cy="190" r="24" fill="#E39B35" fillOpacity="0.85" />
            </g>
          ))}
          <polygon points="270,282 310,252 350,282" fill="#3B2316" />
          <rect x="278" y="282" width="64" height="38" fill="#4F2F1D" />
          <rect x="303" y="294" width="14" height="14" fill="#F8D27C" />
        </svg>
      );

    case 'alps':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="alpsSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#2B5876" />
              <stop offset="60%" stopColor="#77A7B8" />
              <stop offset="100%" stopColor="#DCEAE8" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#alpsSky)" />
          <polygon points="40,280 220,95 390,280" fill="#3D616B" />
          <polygon points="220,95 275,165 245,156 220,175 190,152 165,166" fill="#F5F8F7" />
          <polygon points="260,295 430,120 600,295" fill="#2E4E57" />
          <polygon points="430,120 475,172 448,165 426,182 400,164" fill="#EEF4F3" />
          <path d="M0 265 Q180 238 360 272 T600 258 L600 360 L0 360 Z" fill="#3C735B" />
          <path d="M0 308 Q250 285 600 315 L600 360 L0 360 Z" fill="#26503F" />
        </svg>
      );

    case 'starry':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="starSky" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stopColor="#101E33" />
              <stop offset="55%" stopColor="#23486A" />
              <stop offset="100%" stopColor="#487B8C" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#starSky)" />
          {/* 银河光带 */}
          <path d="M100 0 Q290 120 480 240" stroke="#9ED3E8" strokeWidth="52" strokeOpacity="0.14" fill="none" />
          {[
            [80, 45], [150, 75], [210, 38], [260, 102], [320, 66], [375, 118], [440, 52], [510, 92], [545, 42],
          ].map(([cx, cy], i) => (
            <circle key={i} cx={cx} cy={cy} r={i % 3 === 0 ? 2 : 1.3} fill="#FFF8DC" />
          ))}
          <polygon points="0,275 160,185 320,255 470,175 600,250 600,360 0,360" fill="#162B3C" />
          <rect x="0" y="280" width="600" height="80" fill="#1D4457" />
        </svg>
      );

    case 'desert':
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="desSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#2E4C66" />
              <stop offset="50%" stopColor="#C8754A" />
              <stop offset="100%" stopColor="#F4C78D" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill="url(#desSky)" />
          <circle cx="150" cy="96" r="36" fill="#FCE5BA" fillOpacity="0.9" />
          <path d="M0 245 Q140 190 290 235 T600 215 L600 360 L0 360 Z" fill="#C97442" />
          <path d="M0 280 Q210 230 410 278 T600 255 L600 360 L0 360 Z" fill="#9E4B26" />
          <path d="M0 322 Q190 295 390 328 T600 310 L600 360 L0 360 Z" fill="#6F3119" />
        </svg>
      );

    case 'dali':
    default:
      return (
        <svg viewBox="0 0 600 360" preserveAspectRatio="xMidYMid slice" className="h-full w-full">
          <defs>
            <linearGradient id="daliSky" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#244E63" />
              <stop offset="55%" stopColor="#5D92A0" />
              <stop offset="100%" stopColor="#DCE8DF" />
            </linearGradient>
          </defs>
          <rect width="600" height="360" fill={fallbackGradient ? 'url(#daliSky)' : 'url(#daliSky)'} />
          <circle cx="445" cy="112" r="44" fill="#FDF2D5" fillOpacity="0.88" />
          {/* 苍山层叠与云带 */}
          <path d="M0 235 Q130 140 270 210 T600 180 L600 360 L0 360 Z" fill="#325D6A" />
          <path d="M60 205 Q210 185 370 210 T580 198" stroke="#F4F6F1" strokeOpacity="0.48" strokeWidth="14" strokeLinecap="round" fill="none" />
          {/* 洱海湖面 */}
          <rect x="0" y="255" width="600" height="105" fill="#295264" />
          <path d="M120 295 Q290 285 480 298" stroke="#C8E1DF" strokeOpacity="0.4" strokeWidth="3" fill="none" />
          <path d="M180 322 Q330 315 440 324" stroke="#F7DEB0" strokeOpacity="0.35" strokeWidth="2.5" fill="none" />
        </svg>
      );
  }
};
