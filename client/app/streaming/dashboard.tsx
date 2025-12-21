import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, ScrollView, TouchableOpacity, Image, FlatList, RefreshControl, ActivityIndicator, Alert } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Play, Eye, Clock, Video as VideoIcon, Film, Users, BarChart3, Plus, Settings, Trash2 } from 'lucide-react-native';
import { streamingService } from '@/domain/streaming/logic/streaming.service';
import { Stream, VOD, StreamerStats, Streamer } from '@/domain/streaming/types/streaming';

type TabType = 'overview' | 'streams' | 'vods';

export default function StreamerDashboardScreen() {
    const router = useRouter();
    const [streamerStatus, setStreamerStatus] = useState<Streamer | null>(null);
    const [stats, setStats] = useState<StreamerStats | null>(null);
    const [streams, setStreams] = useState<Stream[]>([]);
    const [vods, setVods] = useState<VOD[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [activeTab, setActiveTab] = useState<TabType>('overview');

    const fetchData = useCallback(async () => {
        try {
            const status = await streamingService.getStreamerStatus();
            setStreamerStatus(status);

            if (status?.status === 'approved') {
                const [statsData, streamsData, vodsData] = await Promise.all([
                    streamingService.getStreamerStats().catch(() => null),
                    streamingService.getMyStreams().catch(() => []),
                    streamingService.getMyVODs().catch(() => []),
                ]);
                setStats(statsData);
                setStreams(streamsData);
                setVods(vodsData);
            }
        } catch (error) {
            console.error('Failed to fetch dashboard data:', error);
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

    const handleDeleteVOD = async (vodId: string) => {
        Alert.alert(
            'Delete Video',
            'Are you sure you want to delete this video?',
            [
                { text: 'Cancel', style: 'cancel' },
                {
                    text: 'Delete',
                    style: 'destructive',
                    onPress: async () => {
                        try {
                            await streamingService.deleteVOD(vodId);
                            setVods(prev => prev.filter(v => v.id !== vodId));
                        } catch (error) {
                            Alert.alert('Error', 'Failed to delete video');
                        }
                    }
                },
            ]
        );
    };

    const formatNumber = (num: number): string => {
        if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
        if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
        return num.toString();
    };

    const formatDuration = (seconds: number): string => {
        const mins = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    };

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-gray-50 items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    // Not a streamer yet
    if (!streamerStatus || streamerStatus.status !== 'approved') {
        return (
            <SafeAreaView className="flex-1 bg-gray-50">
                <View className="flex-row items-center px-4 py-3 bg-white border-b border-gray-100">
                    <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                        <ArrowLeft size={24} color="#111827" />
                    </TouchableOpacity>
                    <Text className="flex-1 text-xl font-bold text-gray-900 ml-2">Streamer Dashboard</Text>
                </View>

                <View className="flex-1 items-center justify-center p-8">
                    <VideoIcon size={64} color="#4F46E5" />
                    <Text className="text-2xl font-bold text-gray-900 mt-6">Become a Streamer</Text>
                    <Text className="text-gray-500 text-center mt-2">
                        {streamerStatus?.status === 'pending'
                            ? 'Your application is pending review. We\'ll notify you once approved!'
                            : 'Apply to become a streamer and share your content with the world.'
                        }
                    </Text>
                    {streamerStatus?.status !== 'pending' && (
                        <TouchableOpacity
                            className="bg-indigo-600 px-8 py-4 rounded-xl mt-6"
                            onPress={() => router.push('/streaming/apply' as never)}
                        >
                            <Text className="text-white font-bold">Apply Now</Text>
                        </TouchableOpacity>
                    )}
                    {streamerStatus?.status === 'rejected' && (
                        <View className="bg-red-50 p-4 rounded-xl mt-4">
                            <Text className="text-red-700 text-center">Your previous application was rejected. You can apply again.</Text>
                        </View>
                    )}
                </View>
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="flex-row items-center justify-between px-4 py-3 bg-white border-b border-gray-100">
                <View className="flex-row items-center">
                    <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                        <ArrowLeft size={24} color="#111827" />
                    </TouchableOpacity>
                    <Text className="text-xl font-bold text-gray-900 ml-2">Dashboard</Text>
                </View>
                <TouchableOpacity
                    className="bg-indigo-600 px-4 py-2 rounded-full flex-row items-center"
                    onPress={() => router.push('/streaming/go-live' as never)}
                >
                    <Play size={16} color="#fff" fill="#fff" />
                    <Text className="text-white font-bold ml-1">Go Live</Text>
                </TouchableOpacity>
            </View>

            {/* Tabs */}
            <View className="flex-row bg-white border-b border-gray-100 px-4">
                {(['overview', 'streams', 'vods'] as TabType[]).map((tab) => (
                    <TouchableOpacity
                        key={tab}
                        className={`py-3 mr-6 ${activeTab === tab ? 'border-b-2 border-indigo-600' : ''}`}
                        onPress={() => setActiveTab(tab)}
                    >
                        <Text className={activeTab === tab ? 'text-indigo-600 font-bold capitalize' : 'text-gray-500 capitalize'}>
                            {tab}
                        </Text>
                    </TouchableOpacity>
                ))}
            </View>

            <ScrollView
                className="flex-1"
                refreshControl={<RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />}
            >
                {activeTab === 'overview' && (
                    <View className="p-4">
                        {/* Stats Grid */}
                        <View className="flex-row flex-wrap -mx-1">
                            <View className="w-1/2 p-1">
                                <View className="bg-white rounded-xl p-4 items-center">
                                    <View className="w-12 h-12 bg-indigo-100 rounded-full items-center justify-center mb-2">
                                        <VideoIcon size={24} color="#4F46E5" />
                                    </View>
                                    <Text className="text-2xl font-bold text-gray-900">{stats?.total_streams || 0}</Text>
                                    <Text className="text-gray-500 text-sm">Total Streams</Text>
                                </View>
                            </View>
                            <View className="w-1/2 p-1">
                                <View className="bg-white rounded-xl p-4 items-center">
                                    <View className="w-12 h-12 bg-green-100 rounded-full items-center justify-center mb-2">
                                        <Film size={24} color="#10B981" />
                                    </View>
                                    <Text className="text-2xl font-bold text-gray-900">{stats?.total_vods || 0}</Text>
                                    <Text className="text-gray-500 text-sm">Videos</Text>
                                </View>
                            </View>
                            <View className="w-1/2 p-1">
                                <View className="bg-white rounded-xl p-4 items-center">
                                    <View className="w-12 h-12 bg-purple-100 rounded-full items-center justify-center mb-2">
                                        <Eye size={24} color="#8B5CF6" />
                                    </View>
                                    <Text className="text-2xl font-bold text-gray-900">{formatNumber(stats?.total_views || 0)}</Text>
                                    <Text className="text-gray-500 text-sm">Total Views</Text>
                                </View>
                            </View>
                            <View className="w-1/2 p-1">
                                <View className="bg-white rounded-xl p-4 items-center">
                                    <View className="w-12 h-12 bg-amber-100 rounded-full items-center justify-center mb-2">
                                        <Users size={24} color="#F59E0B" />
                                    </View>
                                    <Text className="text-2xl font-bold text-gray-900">{formatNumber(stats?.followers || 0)}</Text>
                                    <Text className="text-gray-500 text-sm">Followers</Text>
                                </View>
                            </View>
                        </View>

                        {/* Recent Activity */}
                        <Text className="text-lg font-bold text-gray-900 mt-6 mb-3">Recent Streams</Text>
                        {streams.slice(0, 3).map((stream) => (
                            <TouchableOpacity
                                key={stream.id}
                                className="bg-white rounded-xl p-4 mb-2 flex-row items-center"
                                onPress={() => router.push(`/streaming/${stream.id}` as never)}
                            >
                                <View className={`w-10 h-10 rounded-full items-center justify-center ${stream.status === 'live' ? 'bg-red-100' : 'bg-gray-100'}`}>
                                    <VideoIcon size={20} color={stream.status === 'live' ? '#EF4444' : '#6B7280'} />
                                </View>
                                <View className="flex-1 ml-3">
                                    <Text className="font-medium text-gray-900" numberOfLines={1}>{stream.title}</Text>
                                    <Text className="text-gray-500 text-sm">{stream.viewer_count} viewers</Text>
                                </View>
                                {stream.status === 'live' && (
                                    <View className="bg-red-500 px-2 py-1 rounded">
                                        <Text className="text-white text-xs font-bold">LIVE</Text>
                                    </View>
                                )}
                            </TouchableOpacity>
                        ))}
                    </View>
                )}

                {activeTab === 'streams' && (
                    <View className="p-4">
                        {streams.length === 0 ? (
                            <View className="items-center py-20">
                                <VideoIcon size={48} color="#D1D5DB" />
                                <Text className="text-gray-500 mt-4">No streams yet</Text>
                                <TouchableOpacity
                                    className="bg-indigo-600 px-6 py-3 rounded-xl mt-4"
                                    onPress={() => router.push('/streaming/go-live' as never)}
                                >
                                    <Text className="text-white font-bold">Start Your First Stream</Text>
                                </TouchableOpacity>
                            </View>
                        ) : (
                            streams.map((stream) => (
                                <TouchableOpacity
                                    key={stream.id}
                                    className="bg-white rounded-xl mb-3 overflow-hidden"
                                    onPress={() => router.push(`/streaming/${stream.id}` as never)}
                                >
                                    <Image
                                        source={{ uri: stream.thumbnail || 'https://via.placeholder.com/400x225' }}
                                        className="w-full h-36"
                                        resizeMode="cover"
                                    />
                                    <View className="p-3">
                                        <Text className="font-bold text-gray-900">{stream.title}</Text>
                                        <View className="flex-row items-center mt-1">
                                            <Eye size={12} color="#9CA3AF" />
                                            <Text className="text-gray-500 text-xs ml-1">{stream.viewer_count} viewers</Text>
                                            <Text className="text-gray-400 mx-2">•</Text>
                                            <Text className="text-gray-500 text-xs capitalize">{stream.status}</Text>
                                        </View>
                                    </View>
                                </TouchableOpacity>
                            ))
                        )}
                    </View>
                )}

                {activeTab === 'vods' && (
                    <View className="p-4">
                        {vods.length === 0 ? (
                            <View className="items-center py-20">
                                <Film size={48} color="#D1D5DB" />
                                <Text className="text-gray-500 mt-4">No videos yet</Text>
                                <Text className="text-gray-400 text-sm text-center mt-1">
                                    Stream recordings will appear here
                                </Text>
                            </View>
                        ) : (
                            vods.map((vod) => (
                                <View key={vod.id} className="bg-white rounded-xl mb-3 overflow-hidden">
                                    <TouchableOpacity onPress={() => router.push(`/streaming/vods/${vod.id}` as never)}>
                                        <View className="relative">
                                            <Image
                                                source={{ uri: vod.thumbnail || 'https://via.placeholder.com/400x225' }}
                                                className="w-full h-36"
                                                resizeMode="cover"
                                            />
                                            <View className="absolute bottom-2 right-2 bg-black/80 px-2 py-1 rounded">
                                                <Text className="text-white text-xs">{formatDuration(vod.duration)}</Text>
                                            </View>
                                        </View>
                                    </TouchableOpacity>
                                    <View className="p-3 flex-row items-start justify-between">
                                        <View className="flex-1">
                                            <Text className="font-bold text-gray-900" numberOfLines={1}>{vod.title}</Text>
                                            <View className="flex-row items-center mt-1">
                                                <Eye size={12} color="#9CA3AF" />
                                                <Text className="text-gray-500 text-xs ml-1">{vod.view_count} views</Text>
                                                <Text className="text-gray-400 mx-2">•</Text>
                                                <Text className={`text-xs ${vod.is_published ? 'text-green-600' : 'text-yellow-600'}`}>
                                                    {vod.is_published ? 'Published' : 'Draft'}
                                                </Text>
                                            </View>
                                        </View>
                                        <TouchableOpacity
                                            className="p-2"
                                            onPress={() => handleDeleteVOD(vod.id)}
                                        >
                                            <Trash2 size={18} color="#EF4444" />
                                        </TouchableOpacity>
                                    </View>
                                </View>
                            ))
                        )}
                    </View>
                )}
            </ScrollView>
        </SafeAreaView>
    );
}
