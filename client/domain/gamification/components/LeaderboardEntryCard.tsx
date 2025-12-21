import React, { memo } from 'react';
import { View, Text, Image } from 'react-native';
import { Crown, User } from 'lucide-react-native';
import { LeaderboardEntryCardProps, RANK_STYLES } from '@/domain/gamification/types/gamification';
import { formatScore } from '@/core/lib/utils';

/**
 * Leaderboard entry row component
 * Shows rank, user avatar/name, and score
 * Special styling for top 3 ranks
 */
export const LeaderboardEntryCard = memo(function LeaderboardEntryCard({
    entry,
    rank,
    isCurrentUser = false
}: LeaderboardEntryCardProps) {
    const isTopThree = rank <= 3;
    const rankStyle = RANK_STYLES[rank as keyof typeof RANK_STYLES];

    return (
        <View
            className={`flex-row items-center px-4 py-3 ${isCurrentUser ? 'bg-indigo-50' : 'bg-white'} ${isTopThree ? 'border-l-4' : ''}`}
            style={isTopThree && rankStyle ? { borderLeftColor: rankStyle.bg } : undefined}
        >
            {/* Rank */}
            <View className="w-10 items-center">
                {isTopThree && rankStyle ? (
                    <View
                        className="w-8 h-8 rounded-full items-center justify-center"
                        style={{ backgroundColor: rankStyle.bg }}
                    >
                        {rank === 1 ? (
                            <Crown size={16} color="#fff" />
                        ) : (
                            <Text className="text-white font-bold">{rank}</Text>
                        )}
                    </View>
                ) : (
                    <Text className="text-gray-500 font-medium">{rank}</Text>
                )}
            </View>

            {/* User */}
            <View className="flex-1 flex-row items-center ml-3">
                {entry.user?.avatar_url ? (
                    <Image source={{ uri: entry.user.avatar_url }} className="w-10 h-10 rounded-full" />
                ) : (
                    <View className="w-10 h-10 rounded-full bg-indigo-100 items-center justify-center">
                        <User size={18} color="#4F46E5" />
                    </View>
                )}
                <View className="ml-3">
                    <Text className={`font-medium ${isCurrentUser ? 'text-indigo-600' : 'text-gray-900'}`}>
                        {entry.user?.full_name || 'Anonymous'}
                        {isCurrentUser && ' (You)'}
                    </Text>
                </View>
            </View>

            {/* Score */}
            <View className="items-end">
                <Text className="font-bold text-gray-900">{formatScore(entry.score)}</Text>
                <Text className="text-xs text-gray-500">XP</Text>
            </View>
        </View>
    );
});
