export type ThemePresetID =
  | "amber"
  | "ocean"
  | "sunset"
  | "forest"
  | "dusk"
  | "berry";

export type ThemePreset = {
  id: ThemePresetID;
  label: string;
  pageBackground: string;
  pageGlow: string;
  pageGlowSoft: string;
  paperGradient: string;
  flapGradient: string;
  baseGradient: string;
  accent: string;
  accentStrong: string;
  accentSoft: string;
};

export const THEME_PRESETS: ThemePreset[] = [
  {
    id: "amber",
    label: "琥珀晨光",
    pageBackground:
      "radial-gradient(circle at 16% 14%, rgba(190, 113, 62, 0.22), transparent 24%), radial-gradient(circle at 84% 12%, rgba(124, 82, 43, 0.14), transparent 22%), linear-gradient(180deg, #f8efe4 0%, #ead4bb 100%)",
    pageGlow: "rgba(194, 124, 71, 0.22)",
    pageGlowSoft: "rgba(150, 93, 54, 0.14)",
    paperGradient:
      "linear-gradient(180deg, rgba(255, 252, 248, 0.96) 0%, rgba(249, 239, 226, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #f2e1cc 0%, #fff8f0 100%)",
    baseGradient: "linear-gradient(180deg, #fff9f2 0%, #ead7c4 100%)",
    accent: "#a95832",
    accentStrong: "#7b3618",
    accentSoft: "#f3dcc9",
  },
  {
    id: "ocean",
    label: "海雾薄蓝",
    pageBackground:
      "radial-gradient(circle at 12% 12%, rgba(58, 128, 156, 0.2), transparent 23%), radial-gradient(circle at 86% 10%, rgba(105, 154, 174, 0.16), transparent 21%), linear-gradient(180deg, #eef6f7 0%, #d4e5eb 100%)",
    pageGlow: "rgba(80, 145, 173, 0.22)",
    pageGlowSoft: "rgba(109, 153, 174, 0.14)",
    paperGradient:
      "linear-gradient(180deg, rgba(250, 254, 255, 0.96) 0%, rgba(234, 245, 248, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #dbeef3 0%, #f9fcff 100%)",
    baseGradient: "linear-gradient(180deg, #fbfeff 0%, #dcecf1 100%)",
    accent: "#3f809a",
    accentStrong: "#2b5f73",
    accentSoft: "#d8ebf1",
  },
  {
    id: "sunset",
    label: "晚霞暖橙",
    pageBackground:
      "radial-gradient(circle at 14% 10%, rgba(226, 121, 76, 0.24), transparent 22%), radial-gradient(circle at 84% 16%, rgba(202, 89, 89, 0.18), transparent 24%), linear-gradient(180deg, #fff0e8 0%, #f1d0bf 100%)",
    pageGlow: "rgba(220, 109, 72, 0.24)",
    pageGlowSoft: "rgba(192, 89, 89, 0.16)",
    paperGradient:
      "linear-gradient(180deg, rgba(255, 250, 247, 0.96) 0%, rgba(251, 236, 228, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #f7dfd1 0%, #fff8f3 100%)",
    baseGradient: "linear-gradient(180deg, #fff9f5 0%, #f1d8ca 100%)",
    accent: "#cc6a45",
    accentStrong: "#9a4327",
    accentSoft: "#f5ddd0",
  },
  {
    id: "forest",
    label: "林间微绿",
    pageBackground:
      "radial-gradient(circle at 15% 13%, rgba(80, 131, 107, 0.2), transparent 23%), radial-gradient(circle at 84% 15%, rgba(129, 166, 116, 0.16), transparent 24%), linear-gradient(180deg, #eef4ed 0%, #d8e2d2 100%)",
    pageGlow: "rgba(85, 131, 110, 0.22)",
    pageGlowSoft: "rgba(125, 160, 111, 0.14)",
    paperGradient:
      "linear-gradient(180deg, rgba(251, 254, 250, 0.96) 0%, rgba(237, 245, 234, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #dfebdd 0%, #fbfef8 100%)",
    baseGradient: "linear-gradient(180deg, #fbfef9 0%, #dfe8da 100%)",
    accent: "#56846d",
    accentStrong: "#355844",
    accentSoft: "#dbe9dd",
  },
  {
    id: "dusk",
    label: "暮光灰蓝",
    pageBackground:
      "radial-gradient(circle at 17% 13%, rgba(90, 101, 149, 0.22), transparent 22%), radial-gradient(circle at 84% 13%, rgba(123, 112, 150, 0.16), transparent 21%), linear-gradient(180deg, #eef0f8 0%, #d8d9eb 100%)",
    pageGlow: "rgba(95, 108, 160, 0.24)",
    pageGlowSoft: "rgba(118, 109, 150, 0.16)",
    paperGradient:
      "linear-gradient(180deg, rgba(251, 252, 255, 0.96) 0%, rgba(239, 240, 248, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #dfe2f4 0%, #fbfbff 100%)",
    baseGradient: "linear-gradient(180deg, #fbfbff 0%, #e0e2f0 100%)",
    accent: "#5f6ba3",
    accentStrong: "#404a7a",
    accentSoft: "#dbe0f5",
  },
  {
    id: "berry",
    label: "莓果绒雾",
    pageBackground:
      "radial-gradient(circle at 14% 14%, rgba(170, 79, 109, 0.22), transparent 23%), radial-gradient(circle at 84% 12%, rgba(142, 92, 123, 0.16), transparent 22%), linear-gradient(180deg, #f9eef1 0%, #ead7dd 100%)",
    pageGlow: "rgba(174, 83, 112, 0.22)",
    pageGlowSoft: "rgba(142, 91, 123, 0.14)",
    paperGradient:
      "linear-gradient(180deg, rgba(255, 250, 252, 0.96) 0%, rgba(248, 237, 241, 0.94) 100%)",
    flapGradient: "linear-gradient(180deg, #f1dde3 0%, #fffafd 100%)",
    baseGradient: "linear-gradient(180deg, #fffafe 0%, #eddde2 100%)",
    accent: "#a54d6d",
    accentStrong: "#7d3350",
    accentSoft: "#f1d8e0",
  },
];
