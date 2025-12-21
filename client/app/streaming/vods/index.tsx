import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, RefreshControl, ActivityIndicator, TextInput } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Play, Clock, Eye, Search, Film } from 'lucide-react-native';
import { streamingService } from '@/domain/streaming/logic/streaming.service';
import { VOD } from '@/domain/streaming/types/streaming';

export default function VODBrowserScreen() {
    const router = useRouter();
    const [vods, setVods] = useState<VOD[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [search, setSearch] = useState('');
    const [page, setPage] = useState(1);
    const [hasMore, setHasMore] = useState(true);
    const [loadingMore, setLoadingMore] = useState(false);

    const fetchVODs = useCallback(async (pageNum = 1, refresh = false) => {
        try {
            const result = await streamingService.getVODs(pageNum);
            if (refresh || pageNum === 1) {
                setVods(result.vods);
            } else {
                setVods(prev => [...prev, ...result.vods]);
            }
            setHasMore(result.hasMore);
            setPage(pageNum);
        } catch (error) {
            console.error('Failed to fetch VODs:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
            setLoadingMore(false);
        }
    }, []);

    useEffect(() => {
        fetchVODs(1);
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchVODs(1, true);
    };

    const handleLoadMore = () => {
        if (!loadingMore && hasMore) {
            setLoadingMore(true);
            fetchVODs(page + 1);
        }
    };

    const formatDuration = (seconds: number): string => {
        const hrs = Math.floor(seconds / 3600);
        const mins = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;
        if (hrs > 0) {
            return `${hrs}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
        }
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    };

    const formatViews = (count: number): string => {
        if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M`;
        if (count >= 1000) return `${(count / 1000).toFixed(1)}K`;
        return count.toString();
    };

    const filteredVods = search
        ? vods.filter(v => v.title.toLowerCase().includes(search.toLowerCase()))
        : vods;

    const renderVOD = ({ item }: { item: VOD }) => (
        <TouchableOpacity
            className="bg-white rounded-xl overflow-hidden mb-4 shadow-sm"
            onPress={() => router.push(`/streaming/vods/${item.id}` as never)}
            activeOpacity={0.7}
        >
            <View className="relative">
                <Image
                    source={{ uri: item.thumbnail || 'https://via.placeholder.com/400x225' }}
                    className="w-full h-44"
                    resizeMode="cover"
                />
                {/* Duration Badge */}
                <View className="absolute bottom-2 right-2 bg-black/80 px-2 py-1 rounded">
                    <Text className="text-white text-xs font-medium">{formatDuration(item.duration)}</Text>
                </View>
                {/* Play Overlay */}
                <View className="absolute inset-0 items-center justify-center">
                    <View className="w-14 h-14 bg-white/90 rounded-full items-center justify-center">
                        <Play size={24} color="#4F46E5" fill="#4F46E5" />
                    </View>
                </View>
            </View>

            <View className="p-3">
                <View className="flex-row">
                    {item.streamer?.avatar_url ? (
                        <Image source={{ uri: item.streamer.avatar_url }} className="w-10 h-10 rounded-full" />
                    ) : (
                        <View className="w-10 h-10 rounded-full bg-indigo-100 items-center justify-center">
                            <Text className="text-indigo-600 font-bold">{item.streamer?.full_name?.[0] || 'V'}</Text>
                        </View>
                    )}
                    <View className="flex-1 ml-3">
                        <Text className="font-bold text-gray-900" numberOfLines={2}>{item.title}</Text>
                        <Text className="text-gray-500 text-sm mt-0.5">{item.streamer?.full_name || 'Unknown'}</Text>
                        <View className="flex-row items-center mt-1">
                            <Eye size={12} color="#9CA3AF" />
                            <Text className="text-gray-400 text-xs ml-1">{formatViews(item.view_count)} views</Text>
                            <Text className="text-gray-400 text-xs mx-1">•</Text>
                            <Text className="text-gray-400 text-xs">
                                {new Date(item.created_at).toLocaleDateString()}
                            </Text>
                        </View>
                    </View>
                </View>
            </View>
        </TouchableOpacity>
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
                <Text className="flex-1 text-xl font-bold text-gray-900 ml-2">Videos</Text>
            </View>

            {/* Search */}
            <View className="px-4 py-3 bg-white border-b border-gray-100">
                <View className="flex-row items-center bg-gray-100 rounded-xl px-4 py-3">
                    <Search size={20} color="#9CA3AF" />
                    <TextInput
                        className="flex-1 ml-3 text-base text-gray-900"
                        placeholder="Search videos..."
                        placeholderTextColor="#9CA3AF"
                        value={search}
                        onChangeText={setSearch}
                    />
                </View>
            </View>

            {/* VOD List */}
            <FlatList
                data={filteredVods}
                renderItem={renderVOD}
                keyExtractor={(item) => item.id}
                contentContainerStyle={{ padding: 16 }}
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
                    <View className="items-center justify-center py-20">
                        <Film size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No videos found</Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
