import { Minus, Sparkles, TrendingDown, TrendingUp, type LucideIcon } from "lucide-react";
import type { Direction } from "@/lib/insights/trends";

/** Icon and colour of each trend direction. */
export const DIRECTION_STYLE: Record<Direction, { icon: LucideIcon; tint: string }> = {
  rising: { icon: TrendingUp, tint: "bg-status-success-bg text-status-success-fg" },
  new: { icon: Sparkles, tint: "bg-status-info-bg text-status-info-fg" },
  stable: { icon: Minus, tint: "bg-status-pending-bg text-status-pending-fg" },
  declining: { icon: TrendingDown, tint: "bg-status-danger-bg text-status-danger-fg" },
};
