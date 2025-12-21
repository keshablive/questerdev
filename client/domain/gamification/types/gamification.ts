export interface Level {
    id: string;
    tenant_id: string;
    user_id: string;
    current_level: number;
    total_xp: number;
    total_coins: number;
    tier: 'bronze' | 'silver' | 'gold' | 'platinum' | 'diamond';
    created_at: string;
    updated_at: string;
}

export interface LevelThreshold {
    level: number;
    xp_required: number;
    tier: 'bronze' | 'silver' | 'gold' | 'platinum' | 'diamond';
}

export interface XPTransaction {
    id: string;
    user_id: string;
    amount: number;
    reason: string;
    source_type: string;
    source_id: string;
    created_at: string;
}

export interface Badge {
    id: string;
    tenant_id: string;
    name: string;
    description: string;
    type: string;
    icon: string;
    criteria: string;
    rarity: 'common' | 'rare' | 'epic' | 'legendary';
    is_active: boolean;
    created_at: string;
}

export interface UserBadge {
    id: string;
    tenant_id: string;
    user_id: string;
    badge_id: string;
    badge?: Badge;
    earned_at: string;
}

export interface LeaderboardEntry {
    id: string;
    tenant_id: string;
    user_id: string;
    type: string;
    score: number;
    rank: number;
    period: string;
    updated_at: string;
    user?: {
        id: string;
        email: string;
        full_name?: string;
        avatar_url?: string;
    };
}

export interface UserRank {
    rank: number;
    total_users: number;
    percentile: number;
}

export interface GamificationStats {
    level: Level;
    rank: UserRank;
    badges_count: number;
    next_level_xp: number;
}

// ==========================================
// COMPONENT PROPS (Task 7)
// ==========================================

/** Props for BadgeCard component */
export interface BadgeCardProps {
    badge: Badge & { is_earned: boolean; earned_at?: string };
    onPress?: () => void;
}

/** Props for LeaderboardEntryCard component */
export interface LeaderboardEntryCardProps {
    entry: LeaderboardEntry;
    rank: number;
    isCurrentUser?: boolean;
}

/** Props for XPTransactionItem component */
export interface XPTransactionItemProps {
    transaction: XPTransaction;
    showDate: boolean;
}

// ==========================================
// STYLING CONSTANTS (Tasks 6, 8, 14)
// ==========================================

/** Color scheme for badge rarity levels */
export const RARITY_COLORS: Record<string, { bg: string; light: string }> = {
    common: { bg: '#9CA3AF', light: '#F3F4F6' },
    rare: { bg: '#3B82F6', light: '#DBEAFE' },
    epic: { bg: '#8B5CF6', light: '#EDE9FE' },
    legendary: { bg: '#F59E0B', light: '#FEF3C7' },
};

/** Styling for top 3 leaderboard ranks */
export const RANK_STYLES: Record<number, { bg: string; color: string }> = {
    1: { bg: '#FFD700', color: '#B8860B' },  // Gold
    2: { bg: '#C0C0C0', color: '#808080' },  // Silver
    3: { bg: '#CD7F32', color: '#8B4513' },  // Bronze
};

/** Icon mapping for XP transaction sources */
export const SOURCE_ICONS: Record<string, { color: string; bg: string }> = {
    quest: { color: '#4F46E5', bg: '#EEF2FF' },
    lesson: { color: '#10B981', bg: '#ECFDF5' },
    badge: { color: '#F59E0B', bg: '#FEF3C7' },
    assessment: { color: '#8B5CF6', bg: '#F3E8FF' },
    default: { color: '#6B7280', bg: '#F3F4F6' },
};

/** Get source icon config with fallback */
export function getSourceIconConfig(sourceType: string) {
    return SOURCE_ICONS[sourceType.toLowerCase()] || SOURCE_ICONS.default;
}

/** Get rarity color with fallback */
export function getRarityColor(rarity: string) {
    return RARITY_COLORS[rarity.toLowerCase()] || RARITY_COLORS.common;
}

