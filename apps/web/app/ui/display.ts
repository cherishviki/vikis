export function getDisplayInitial(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) {
    return "匿";
  }
  return trimmed.slice(0, 1).toUpperCase();
}

export function getReadableQuoteContent(content: string): string {
  const trimmed = content.trim();
  if (!trimmed || /^[?\s？]+$/.test(trimmed)) {
    return "这封信的原文暂时无法正确显示。";
  }
  return trimmed;
}

export function formatDisplayDate(value?: string): string {
  if (!value) {
    return "刚刚靠岸";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "刚刚靠岸";
  }
  return date.toLocaleDateString("zh-CN", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}
