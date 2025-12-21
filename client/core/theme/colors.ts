/**
 * Design tokens for tier/rank colors used across the app
 * These represent gamification level tiers
 */
export const TIER_COLORS: Record<string, string> = {
    bronze: '#CD7F32',
    silver: '#C0C0C0',
    gold: '#FFD700',
    platinum: '#E5E4E2',
    diamond: '#B9F2FF',
};

/**
 * Get tier color with fallback
 */
export function getTierColor(tier: string): string {
    return TIER_COLORS[tier.toLowerCase()] || TIER_COLORS.bronze;
}
