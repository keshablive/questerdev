import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, RefreshControl, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, TrendingUp, Zap } from 'lucide-react-native';
import { gamificationService } from '@/domain/gamification/logic/gamification.service';
import { XPTransaction } from '@/domain/gamification/types/gamification';
import { XPTransactionItem } from '@/domain/gamification/components';

export default function XPHistoryScreen() {
    const router = useRouter();
    const [transactions, setTransactions] = useState<XPTransaction[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [page, setPage] = useState(1);
    const [hasMore, setHasMore] = useState(true);
    const [loadingMore, setLoadingMore] = useState(false);
    const [totalXP, setTotalXP] = useState(0);

    const fetchData = useCallback(async (pageNum = 1, refresh = false) => {
        try {
            const result = await gamificationService.getXPHistory(pageNum);

            if (refresh || pageNum === 1) {
                setTransactions(result.transactions);
                // Calculate total from first page
                const total = result.transactions.reduce((sum, tx) => sum + tx.amount, 0);
                setTotalXP(total);
            } else {
                setTransactions(prev => [...prev, ...result.transactions]);
            }

            setHasMore(result.transactions.length >= 20);
            setPage(pageNum);
        } catch (error) {
            console.error('Failed to fetch XP history:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
            setLoadingMore(false);
        }
    }, []);

    useEffect(() => {
        fetchData(1);
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchData(1, true);
    };

    const handleLoadMore = () => {
        if (!loadingMore && hasMore) {
            setLoadingMore(true);
            fetchData(page + 1);
        }
    };

    const shouldShowDate = (index: number): boolean => {
        if (index === 0) return true;
        const curr = new Date(transactions[index].created_at).toDateString();
        const prev = new Date(transactions[index - 1].created_at).toDateString();
        return curr !== prev;
    };

    const renderTransaction = ({ item, index }: { item: XPTransaction; index: number }) => (
        <XPTransactionItem transaction={item} showDate={shouldShowDate(index)} />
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
                <Text className="flex-1 text-xl font-bold text-gray-900 ml-2">XP History</Text>
            </View>

            {/* Summary */}
            <View className="bg-gradient-to-r from-indigo-600 to-purple-600 mx-4 mt-4 p-6 rounded-xl">
                <View className="flex-row items-center justify-center">
                    <TrendingUp size={24} color="#fff" />
                    <Text className="text-white text-3xl font-bold ml-2">{totalXP.toLocaleString()}</Text>
                    <Text className="text-white/80 ml-2">XP earned</Text>
                </View>
            </View>

            {/* Transactions List */}
            <FlatList
                data={transactions}
                renderItem={renderTransaction}
                keyExtractor={(item) => item.id}
                className="flex-1 mt-4"
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                onEndReached={handleLoadMore}
                onEndReachedThreshold={0.5}
                ListFooterComponent={loadingMore ? (
                    <View className="py-4">
                        <ActivityIndicator color="#4F46E5" />
                    </View>
                ) : null}
                ListEmptyComponent={
                    <View className="items-center py-20">
                        <Zap size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No XP history yet</Text>
                        <Text className="text-gray-400 text-sm">Complete activities to earn XP!</Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
