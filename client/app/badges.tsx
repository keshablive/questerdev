import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, RefreshControl, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Award } from 'lucide-react-native';
import { gamificationService } from '@/domain/gamification/logic/gamification.service';
import { Badge, UserBadge } from '@/domain/gamification/types/gamification';
import { BadgeCard } from '@/domain/gamification/components';

export default function BadgesScreen() {
    const router = useRouter();
    const [allBadges, setAllBadges] = useState<Badge[]>([]);
    const [myBadges, setMyBadges] = useState<UserBadge[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [tab, setTab] = useState<'all' | 'earned'>('all');

    const fetchData = useCallback(async () => {
        try {
            const [all, earned] = await Promise.all([
                gamificationService.getAllBadges(),
                gamificationService.getMyBadges(),
            ]);
            setAllBadges(all);
            setMyBadges(earned);
        } catch (error) {
            console.error('Failed to fetch badges:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, []);

    useEffect(() => {
        fetchData();
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchData();
    };

    const earnedBadgeIds = new Set(myBadges.map(b => b.badge_id));

    const getDisplayBadges = () => {
        if (tab === 'earned') {
            return myBadges.map(ub => ({
                ...ub.badge!,
                earned_at: ub.earned_at,
                is_earned: true,
            }));
        }
        return allBadges.map(b => ({
            ...b,
            is_earned: earnedBadgeIds.has(b.id),
            earned_at: myBadges.find(ub => ub.badge_id === b.id)?.earned_at,
        }));
    };

    const renderBadge = ({ item }: { item: Badge & { is_earned: boolean; earned_at?: string } }) => (
        <BadgeCard badge={item} />
    );

    if (loading) {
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
                <Text className="flex-1 text-xl font-bold text-gray-900 ml-2">Badges</Text>
            </View>

            {/* Stats */}
            <View className="flex-row items-center justify-center py-4 bg-white border-b border-gray-100">
                <View className="items-center px-6">
                    <Text className="text-3xl font-bold text-indigo-600">{myBadges.length}</Text>
                    <Text className="text-gray-500">Earned</Text>
                </View>
                <View className="w-px h-10 bg-gray-200" />
                <View className="items-center px-6">
                    <Text className="text-3xl font-bold text-gray-400">{allBadges.length - myBadges.length}</Text>
                    <Text className="text-gray-500">Locked</Text>
                </View>
            </View>

            {/* Tabs */}
            <View className="flex-row px-4 py-3 bg-white">
                <TouchableOpacity
                    className={`flex-1 py-2 items-center rounded-full mr-2 ${tab === 'all' ? 'bg-indigo-600' : 'bg-gray-100'}`}
                    onPress={() => setTab('all')}
                >
                    <Text className={tab === 'all' ? 'text-white font-medium' : 'text-gray-600'}>All Badges</Text>
                </TouchableOpacity>
                <TouchableOpacity
                    className={`flex-1 py-2 items-center rounded-full ml-2 ${tab === 'earned' ? 'bg-indigo-600' : 'bg-gray-100'}`}
                    onPress={() => setTab('earned')}
                >
                    <Text className={tab === 'earned' ? 'text-white font-medium' : 'text-gray-600'}>Earned ({myBadges.length})</Text>
                </TouchableOpacity>
            </View>

            {/* Badges Grid */}
            <FlatList
                data={getDisplayBadges()}
                renderItem={renderBadge}
                keyExtractor={(item) => item.id}
                numColumns={2}
                columnWrapperStyle={{ justifyContent: 'space-between', paddingHorizontal: 16 }}
                contentContainerStyle={{ paddingVertical: 16 }}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ListEmptyComponent={
                    <View className="items-center py-20">
                        <Award size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">
                            {tab === 'earned' ? 'No badges earned yet' : 'No badges available'}
                        </Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
