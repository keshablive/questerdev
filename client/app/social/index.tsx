import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, RefreshControl, ActivityIndicator, TextInput } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Heart, MessageCircle, Share2, MoreHorizontal, Plus, User } from 'lucide-react-native';
import { socialService } from '@/domain/social/logic/social.service';
import { Post } from '@/domain/social/types/social';
import { NotificationBell } from '@/domain/notification/components';

export default function SocialFeedScreen() {
    const router = useRouter();
    const [posts, setPosts] = useState<Post[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [loadingMore, setLoadingMore] = useState(false);
    const [page, setPage] = useState(1);
    const [hasMore, setHasMore] = useState(true);

    const fetchPosts = useCallback(async (pageNum = 1, refresh = false) => {
        try {
            const result = await socialService.getFeed(pageNum);
            if (refresh || pageNum === 1) {
                setPosts(result.posts);
            } else {
                setPosts(prev => [...prev, ...result.posts]);
            }
            setHasMore(result.hasMore);
            setPage(pageNum);
        } catch (error) {
            console.error('Failed to fetch posts:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
            setLoadingMore(false);
        }
    }, []);

    useEffect(() => {
        fetchPosts(1);
    }, []);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchPosts(1, true);
    };

    const handleLoadMore = () => {
        if (!loadingMore && hasMore) {
            setLoadingMore(true);
            fetchPosts(page + 1);
        }
    };

    const handleLike = async (postId: string) => {
        try {
            const result = await socialService.togglePostLike(postId);
            setPosts(prev => prev.map(p =>
                p.id === postId
                    ? { ...p, is_liked: result.is_liked, like_count: result.like_count }
                    : p
            ));
        } catch (error) {
            console.error('Failed to toggle like:', error);
        }
    };

    const formatTimeAgo = (dateString: string): string => {
        const date = new Date(dateString);
        const now = new Date();
        const diffMs = now.getTime() - date.getTime();
        const diffMins = Math.floor(diffMs / 60000);
        const diffHours = Math.floor(diffMs / 3600000);
        const diffDays = Math.floor(diffMs / 86400000);

        if (diffMins < 1) return 'Just now';
        if (diffMins < 60) return `${diffMins}m`;
        if (diffHours < 24) return `${diffHours}h`;
        if (diffDays < 7) return `${diffDays}d`;
        return date.toLocaleDateString();
    };

    const renderPost = ({ item }: { item: Post }) => (
        <View className="bg-white mb-2">
            {/* Post Header */}
            <TouchableOpacity
                className="flex-row items-center px-4 py-3"
                onPress={() => item.user && router.push(`/social/profile/${item.user.id}` as never)}
            >
                {item.user?.avatar_url ? (
                    <Image
                        source={{ uri: item.user.avatar_url }}
                        className="w-10 h-10 rounded-full"
                    />
                ) : (
                    <View className="w-10 h-10 rounded-full bg-indigo-100 items-center justify-center">
                        <User size={20} color="#4F46E5" />
                    </View>
                )}
                <View className="flex-1 ml-3">
                    <Text className="font-bold text-gray-900">{item.user?.full_name || 'Anonymous'}</Text>
                    <Text className="text-gray-400 text-xs">{formatTimeAgo(item.created_at)}</Text>
                </View>
                <TouchableOpacity className="p-2">
                    <MoreHorizontal size={20} color="#9CA3AF" />
                </TouchableOpacity>
            </TouchableOpacity>

            {/* Post Content */}
            <TouchableOpacity
                className="px-4 pb-3"
                onPress={() => router.push(`/social/post/${item.id}` as never)}
            >
                <Text className="text-gray-800 leading-5">{item.content}</Text>
            </TouchableOpacity>

            {/* Media */}
            {item.media_urls && item.media_urls.length > 0 && (
                <TouchableOpacity onPress={() => router.push(`/social/post/${item.id}` as never)}>
                    <Image
                        source={{ uri: item.media_urls[0] }}
                        className="w-full h-72"
                        resizeMode="cover"
                    />
                </TouchableOpacity>
            )}

            {/* Actions */}
            <View className="flex-row items-center px-4 py-3 border-t border-gray-100">
                <TouchableOpacity
                    className="flex-row items-center mr-6"
                    onPress={() => handleLike(item.id)}
                >
                    <Heart
                        size={22}
                        color={item.is_liked ? '#EF4444' : '#6B7280'}
                        fill={item.is_liked ? '#EF4444' : 'transparent'}
                    />
                    <Text className={`ml-1 ${item.is_liked ? 'text-red-500' : 'text-gray-500'}`}>
                        {item.like_count > 0 ? item.like_count : ''}
                    </Text>
                </TouchableOpacity>

                <TouchableOpacity
                    className="flex-row items-center mr-6"
                    onPress={() => router.push(`/social/post/${item.id}` as never)}
                >
                    <MessageCircle size={22} color="#6B7280" />
                    <Text className="text-gray-500 ml-1">
                        {item.comment_count > 0 ? item.comment_count : ''}
                    </Text>
                </TouchableOpacity>

                <TouchableOpacity className="flex-row items-center">
                    <Share2 size={20} color="#6B7280" />
                </TouchableOpacity>
            </View>
        </View>
    );

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-gray-100 items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-gray-100">
            {/* Header */}
            <View className="flex-row items-center justify-between px-4 py-3 bg-white border-b border-gray-100">
                <Text className="text-2xl font-bold text-gray-900">Feed</Text>
                <View className="flex-row items-center">
                    <NotificationBell color="#374151" />
                </View>
            </View>

            {/* Feed */}
            <FlatList
                data={posts}
                renderItem={renderPost}
                keyExtractor={(item) => item.id}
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
                    <View className="flex-1 items-center justify-center py-20">
                        <MessageCircle size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No posts yet</Text>
                        <Text className="text-gray-400 text-sm">Be the first to share something!</Text>
                    </View>
                }
            />

            {/* Create Post FAB */}
            <TouchableOpacity
                className="absolute bottom-6 right-6 w-14 h-14 bg-indigo-600 rounded-full items-center justify-center shadow-lg"
                onPress={() => router.push('/social/create' as never)}
            >
                <Plus size={28} color="#fff" />
            </TouchableOpacity>
        </SafeAreaView>
    );
}
