import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, RefreshControl, ActivityIndicator, Alert } from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, User, Settings, Heart, MessageCircle, Grid3X3, Bookmark } from 'lucide-react-native';
import { socialService } from '@/domain/social/logic/social.service';
import { Post, FollowCounts, UserProfile } from '@/domain/social/types/social';
import { useAuth } from '@/domain/iam/hooks/useAuth';

type TabType = 'posts' | 'likes';

export default function UserProfileScreen() {
    const router = useRouter();
    const { userId } = useLocalSearchParams<{ userId: string }>();
    const { user: currentUser } = useAuth();
    const [posts, setPosts] = useState<Post[]>([]);
    const [counts, setCounts] = useState<FollowCounts>({ followers: 0, following: 0, posts: 0 });
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [isFollowing, setIsFollowing] = useState(false);
    const [followLoading, setFollowLoading] = useState(false);
    const [activeTab, setActiveTab] = useState<TabType>('posts');
    const [userProfile, setUserProfile] = useState<UserProfile | null>(null);

    const isOwnProfile = currentUser?.id === userId;

    const fetchData = useCallback(async () => {
        try {
            const [postsData, countsData] = await Promise.all([
                socialService.getUserPosts(userId!),
                socialService.getFollowCounts(userId!),
            ]);
            setPosts(postsData);
            setCounts(countsData);

            // Get user info from first post or set basic info
            if (postsData.length > 0 && postsData[0].user) {
                setUserProfile(postsData[0].user);
                setIsFollowing(postsData[0].user.is_following || false);
            }
        } catch (error) {
            console.error('Failed to fetch profile:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, [userId]);

    useEffect(() => {
        if (userId) fetchData();
    }, [userId]);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchData();
    };

    const handleFollow = async () => {
        if (!userId) return;
        setFollowLoading(true);
        try {
            if (isFollowing) {
                await socialService.unfollow(userId);
                setCounts(prev => ({ ...prev, followers: prev.followers - 1 }));
            } else {
                await socialService.follow(userId);
                setCounts(prev => ({ ...prev, followers: prev.followers + 1 }));
            }
            setIsFollowing(!isFollowing);
        } catch (error) {
            Alert.alert('Error', 'Failed to update follow status');
        } finally {
            setFollowLoading(false);
        }
    };

    const renderPost = ({ item }: { item: Post }) => {
        if (item.media_urls && item.media_urls.length > 0) {
            return (
                <TouchableOpacity
                    className="w-1/3 aspect-square p-0.5"
                    onPress={() => router.push(`/social/post/${item.id}` as never)}
                >
                    <Image
                        source={{ uri: item.media_urls[0] }}
                        className="w-full h-full"
                        resizeMode="cover"
                    />
                </TouchableOpacity>
            );
        }

        return (
            <TouchableOpacity
                className="w-1/3 aspect-square p-0.5"
                onPress={() => router.push(`/social/post/${item.id}` as never)}
            >
                <View className="w-full h-full bg-gray-100 items-center justify-center p-2">
                    <Text className="text-gray-600 text-xs text-center" numberOfLines={4}>
                        {item.content}
                    </Text>
                </View>
            </TouchableOpacity>
        );
    };

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-white items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-white">
            {/* Header */}
            <View className="flex-row items-center px-4 py-3 border-b border-gray-100">
                <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                    <ArrowLeft size={24} color="#111827" />
                </TouchableOpacity>
                <Text className="flex-1 text-lg font-bold text-gray-900 ml-2">
                    {userProfile?.username || userProfile?.full_name || 'Profile'}
                </Text>
                {isOwnProfile && (
                    <TouchableOpacity className="p-2">
                        <Settings size={22} color="#374151" />
                    </TouchableOpacity>
                )}
            </View>

            <FlatList
                data={posts}
                renderItem={renderPost}
                keyExtractor={(item) => item.id}
                numColumns={3}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ListHeaderComponent={
                    <View>
                        {/* Profile Info */}
                        <View className="px-4 py-6">
                            <View className="flex-row items-center">
                                {/* Avatar */}
                                {userProfile?.avatar_url ? (
                                    <Image
                                        source={{ uri: userProfile.avatar_url }}
                                        className="w-20 h-20 rounded-full"
                                    />
                                ) : (
                                    <View className="w-20 h-20 rounded-full bg-indigo-100 items-center justify-center">
                                        <User size={40} color="#4F46E5" />
                                    </View>
                                )}

                                {/* Stats */}
                                <View className="flex-1 flex-row ml-6">
                                    <View className="flex-1 items-center">
                                        <Text className="text-xl font-bold text-gray-900">{counts.posts}</Text>
                                        <Text className="text-gray-500 text-sm">Posts</Text>
                                    </View>
                                    <TouchableOpacity
                                        className="flex-1 items-center"
                                        onPress={() => {/* Navigate to followers list */ }}
                                    >
                                        <Text className="text-xl font-bold text-gray-900">{counts.followers}</Text>
                                        <Text className="text-gray-500 text-sm">Followers</Text>
                                    </TouchableOpacity>
                                    <TouchableOpacity
                                        className="flex-1 items-center"
                                        onPress={() => {/* Navigate to following list */ }}
                                    >
                                        <Text className="text-xl font-bold text-gray-900">{counts.following}</Text>
                                        <Text className="text-gray-500 text-sm">Following</Text>
                                    </TouchableOpacity>
                                </View>
                            </View>

                            {/* Name & Bio */}
                            <View className="mt-4">
                                <Text className="font-bold text-gray-900">{userProfile?.full_name}</Text>
                                {userProfile?.bio && (
                                    <Text className="text-gray-600 mt-1">{userProfile.bio}</Text>
                                )}
                            </View>

                            {/* Action Buttons */}
                            <View className="flex-row mt-4">
                                {isOwnProfile ? (
                                    <TouchableOpacity className="flex-1 py-2 rounded-lg border border-gray-300 items-center">
                                        <Text className="font-medium text-gray-700">Edit Profile</Text>
                                    </TouchableOpacity>
                                ) : (
                                    <>
                                        <TouchableOpacity
                                            className={`flex-1 py-2 rounded-lg items-center mr-2 ${isFollowing ? 'border border-gray-300' : 'bg-indigo-600'}`}
                                            onPress={handleFollow}
                                            disabled={followLoading}
                                        >
                                            {followLoading ? (
                                                <ActivityIndicator size="small" color={isFollowing ? '#4F46E5' : '#fff'} />
                                            ) : (
                                                <Text className={`font-medium ${isFollowing ? 'text-gray-700' : 'text-white'}`}>
                                                    {isFollowing ? 'Following' : 'Follow'}
                                                </Text>
                                            )}
                                        </TouchableOpacity>
                                        <TouchableOpacity className="flex-1 py-2 rounded-lg border border-gray-300 items-center ml-2">
                                            <Text className="font-medium text-gray-700">Message</Text>
                                        </TouchableOpacity>
                                    </>
                                )}
                            </View>
                        </View>

                        {/* Tabs */}
                        <View className="flex-row border-t border-gray-100">
                            <TouchableOpacity
                                className={`flex-1 py-3 items-center border-b-2 ${activeTab === 'posts' ? 'border-gray-900' : 'border-transparent'}`}
                                onPress={() => setActiveTab('posts')}
                            >
                                <Grid3X3 size={22} color={activeTab === 'posts' ? '#111827' : '#9CA3AF'} />
                            </TouchableOpacity>
                            <TouchableOpacity
                                className={`flex-1 py-3 items-center border-b-2 ${activeTab === 'likes' ? 'border-gray-900' : 'border-transparent'}`}
                                onPress={() => setActiveTab('likes')}
                            >
                                <Heart size={22} color={activeTab === 'likes' ? '#111827' : '#9CA3AF'} />
                            </TouchableOpacity>
                        </View>
                    </View>
                }
                ListEmptyComponent={
                    <View className="py-20 items-center">
                        <Grid3X3 size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4">No posts yet</Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
