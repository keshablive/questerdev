import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, RefreshControl, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Trophy } from 'lucide-react-native';
import { gamificationService } from '@/domain/gamification/logic/gamification.service';
import { LeaderboardEntry, UserRank } from '@/domain/gamification/types/gamification';
import { LeaderboardEntryCard } from '@/domain/gamification/components';

type LeaderboardType = 'global' | 'weekly' | 'monthly';

export default function LeaderboardsScreen() {
    const router = useRouter();
    const [leaderboard, setLeaderboard] = useState<LeaderboardEntry[]>([]);
    const [myRank, setMyRank] = useState<UserRank | null>(null);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [type, setType] = useState<LeaderboardType>('global');

    const fetchData = useCallback(async () => {
        try {
            let data: LeaderboardEntry[];
            switch (type) {
                case 'weekly':
                    data = await gamificationService.getWeeklyLeaderboard();
                    break;
                case 'monthly':
                    data = await gamificationService.getMonthlyLeaderboard();
                    break;
                default:
                    data = await gamificationService.getGlobalLeaderboard();
            }
            setLeaderboard(data);

            // Also fetch user's rank
            const rank = await gamificationService.getMyRank().catch(() => null);
            setMyRank(rank);
        } catch (error) {
            console.error('Failed to fetch leaderboard:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, [type]);

    useEffect(() => {
        setLoading(true);
        fetchData();
    }, [type]);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchData();
    };

    const renderLeaderboardEntry = ({ item, index }: { item: LeaderboardEntry; index: number }) => {
        const rank = item.rank || index + 1;
        const isCurrentUser = item.user_id === 'current_user'; // Replace with actual check
        return (
            <LeaderboardEntryCard
                entry={item}
                rank={rank}
                isCurrentUser={isCurrentUser}
            />
        );
    };

    if (loading && leaderboard.length === 0) {
        return (
            <SafeAreaView className="flex-1 bg-gray-50 items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="flex-row items-center px-4 py-3 bg-white border-b border-gray-100">
                <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                    <ArrowLeft size={24} color="#111827" />
                </TouchableOpacity>
                <Text className="flex-1 text-xl font-bold text-gray-900 ml-2">Leaderboards</Text>
            </View>

            {/* My Rank Banner */}
            {myRank && (
                <View className="bg-indigo-600 mx-4 mt-4 p-4 rounded-xl flex-row items-center justify-between">
                    <View>
                        <Text className="text-indigo-200 text-sm">Your Rank</Text>
                        <Text className="text-white text-3xl font-bold">#{myRank.rank}</Text>
                    </View>
                    <View className="items-end">
                        <Text className="text-indigo-200 text-sm">Top</Text>
                        <Text className="text-white text-xl font-bold">{myRank.percentile}%</Text>
                    </View>
                </View>
            )}

            {/* Type Tabs */}
            <View className="flex-row px-4 py-3 bg-white mt-2 border-b border-gray-100">
                {(['global', 'weekly', 'monthly'] as LeaderboardType[]).map((t) => (
                    <TouchableOpacity
                        key={t}
                        className={`flex-1 py-2 items-center rounded-full mx-1 ${type === t ? 'bg-indigo-600' : 'bg-gray-100'}`}
                        onPress={() => setType(t)}
                    >
                        <Text className={`capitalize ${type === t ? 'text-white font-medium' : 'text-gray-600'}`}>
                            {t}
                        </Text>
                    </TouchableOpacity>
                ))}
            </View>

            {/* Leaderboard List */}
            <FlatList
                data={leaderboard}
                renderItem={renderLeaderboardEntry}
                keyExtractor={(item, index) => item.id || index.toString()}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ItemSeparatorComponent={() => <View className="h-px bg-gray-100" />}
                ListEmptyComponent={
                    <View className="items-center py-20">
                        <Trophy size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No data available</Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
