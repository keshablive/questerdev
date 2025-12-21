import React, { useState, useEffect, useRef } from 'react';
import { View, Text, ScrollView, TouchableOpacity, Image, TextInput, FlatList, ActivityIndicator, Alert, KeyboardAvoidingView, Platform, Dimensions } from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, ThumbsUp, MessageCircle, Share2, Flag, Eye, Clock, Send, User } from 'lucide-react-native';
import { Video, ResizeMode, AVPlaybackStatus } from 'expo-av';
import { streamingService } from '@/domain/streaming/logic/streaming.service';
import { VOD, VODComment } from '@/domain/streaming/types/streaming';

const { width } = Dimensions.get('window');

export default function VODPlayerScreen() {
    const router = useRouter();
    const { id } = useLocalSearchParams<{ id: string }>();
    const [vod, setVod] = useState<VOD | null>(null);
    const [comments, setComments] = useState<VODComment[]>([]);
    const [loading, setLoading] = useState(true);
    const [newComment, setNewComment] = useState('');
    const [posting, setPosting] = useState(false);
    const videoRef = useRef<Video>(null);
    const [isFullscreen, setIsFullscreen] = useState(false);

    useEffect(() => {
        if (id) fetchData();
    }, [id]);

    const fetchData = async () => {
        try {
            const [vodData, commentsData] = await Promise.all([
                streamingService.getVOD(id!),
                streamingService.getVODComments(id!),
            ]);
            setVod(vodData);
            setComments(commentsData);
        } catch (error) {
            console.error('Failed to fetch VOD:', error);
            Alert.alert('Error', 'Failed to load video');
        } finally {
            setLoading(false);
        }
    };

    const handlePostComment = async () => {
        if (!newComment.trim() || !id) return;

        setPosting(true);
        try {
            const comment = await streamingService.addVODComment(id, newComment.trim());
            setComments(prev => [comment, ...prev]);
            setNewComment('');
        } catch (error) {
            Alert.alert('Error', 'Failed to post comment');
        } finally {
            setPosting(false);
        }
    };

    const handleReport = () => {
        Alert.alert(
            'Report Video',
            'Why are you reporting this video?',
            [
                { text: 'Cancel', style: 'cancel' },
                { text: 'Inappropriate Content', onPress: () => reportVideo('Inappropriate content') },
                { text: 'Spam', onPress: () => reportVideo('Spam') },
                { text: 'Copyright', onPress: () => reportVideo('Copyright violation') },
            ]
        );
    };

    const reportVideo = async (reason: string) => {
        try {
            await streamingService.reportContent('vod', id!, reason);
            Alert.alert('Reported', 'Thank you for your report');
        } catch (error) {
            Alert.alert('Error', 'Failed to submit report');
        }
    };

    const formatDuration = (seconds: number): string => {
        const hrs = Math.floor(seconds / 3600);
        const mins = Math.floor((seconds % 3600) / 60);
        if (hrs > 0) return `${hrs}h ${mins}m`;
        return `${mins} min`;
    };

    const formatViews = (count: number): string => {
        if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M views`;
        if (count >= 1000) return `${(count / 1000).toFixed(1)}K views`;
        return `${count} views`;
    };

    const formatTimeAgo = (dateString: string): string => {
        const date = new Date(dateString);
        const now = new Date();
        const diffDays = Math.floor((now.getTime() - date.getTime()) / 86400000);
        if (diffDays === 0) return 'Today';
        if (diffDays === 1) return 'Yesterday';
        if (diffDays < 7) return `${diffDays} days ago`;
        if (diffDays < 30) return `${Math.floor(diffDays / 7)} weeks ago`;
        return date.toLocaleDateString();
    };

    const renderComment = ({ item }: { item: VODComment }) => (
        <View className="flex-row py-3 border-b border-gray-100">
            {item.user?.avatar_url ? (
                <Image source={{ uri: item.user.avatar_url }} className="w-8 h-8 rounded-full" />
            ) : (
                <View className="w-8 h-8 rounded-full bg-gray-100 items-center justify-center">
                    <User size={16} color="#9CA3AF" />
                </View>
            )}
            <View className="flex-1 ml-3">
                <View className="flex-row items-center">
                    <Text className="font-medium text-gray-900">{item.user?.full_name || 'Anonymous'}</Text>
                    <Text className="text-gray-400 text-xs ml-2">{formatTimeAgo(item.created_at)}</Text>
                </View>
                <Text className="text-gray-700 mt-1">{item.content}</Text>
            </View>
        </View>
    );

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-black items-center justify-center">
                <ActivityIndicator size="large" color="#fff" />
            </SafeAreaView>
        );
    }

    if (!vod) {
        return (
            <SafeAreaView className="flex-1 bg-gray-900 items-center justify-center">
                <Text className="text-white">Video not found</Text>
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-white" edges={['top']}>
            <KeyboardAvoidingView
                className="flex-1"
                behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
            >
                {/* Video Player */}
                <View className="bg-black">
                    <Video
                        ref={videoRef}
                        source={{ uri: vod.video_url }}
                        style={{ width, height: (width * 9) / 16 }}
                        useNativeControls
                        resizeMode={ResizeMode.CONTAIN}
                        shouldPlay={false}
                    />
                </View>

                {/* Back Button Overlay */}
                <TouchableOpacity
                    onPress={() => router.back()}
                    className="absolute top-12 left-4 w-10 h-10 bg-black/50 rounded-full items-center justify-center"
                >
                    <ArrowLeft size={20} color="#fff" />
                </TouchableOpacity>

                <FlatList
                    data={comments}
                    renderItem={renderComment}
                    keyExtractor={(item) => item.id}
                    contentContainerStyle={{ padding: 16 }}
                    ListHeaderComponent={
                        <View className="-mx-4 -mt-4 mb-4">
                            {/* Video Info */}
                            <View className="p-4 border-b border-gray-100">
                                <Text className="text-xl font-bold text-gray-900">{vod.title}</Text>
                                <View className="flex-row items-center mt-2">
                                    <Eye size={14} color="#6B7280" />
                                    <Text className="text-gray-500 text-sm ml-1">{formatViews(vod.view_count)}</Text>
                                    <Clock size={14} color="#6B7280" className="ml-4" />
                                    <Text className="text-gray-500 text-sm ml-1">{formatDuration(vod.duration)}</Text>
                                    <Text className="text-gray-400 text-sm ml-4">{formatTimeAgo(vod.created_at)}</Text>
                                </View>
                            </View>

                            {/* Actions */}
                            <View className="flex-row items-center px-4 py-3 border-b border-gray-100">
                                <TouchableOpacity className="flex-1 items-center">
                                    <ThumbsUp size={22} color="#6B7280" />
                                    <Text className="text-gray-500 text-xs mt-1">Like</Text>
                                </TouchableOpacity>
                                <TouchableOpacity className="flex-1 items-center">
                                    <Share2 size={22} color="#6B7280" />
                                    <Text className="text-gray-500 text-xs mt-1">Share</Text>
                                </TouchableOpacity>
                                <TouchableOpacity className="flex-1 items-center" onPress={handleReport}>
                                    <Flag size={22} color="#6B7280" />
                                    <Text className="text-gray-500 text-xs mt-1">Report</Text>
                                </TouchableOpacity>
                            </View>

                            {/* Streamer Info */}
                            <TouchableOpacity className="flex-row items-center p-4 border-b border-gray-100">
                                {vod.streamer?.avatar_url ? (
                                    <Image source={{ uri: vod.streamer.avatar_url }} className="w-12 h-12 rounded-full" />
                                ) : (
                                    <View className="w-12 h-12 rounded-full bg-indigo-100 items-center justify-center">
                                        <Text className="text-indigo-600 font-bold text-lg">{vod.streamer?.full_name?.[0] || 'S'}</Text>
                                    </View>
                                )}
                                <View className="flex-1 ml-3">
                                    <Text className="font-bold text-gray-900">{vod.streamer?.full_name || 'Unknown'}</Text>
                                    <Text className="text-gray-500 text-sm">Streamer</Text>
                                </View>
                                <TouchableOpacity className="bg-indigo-600 px-4 py-2 rounded-full">
                                    <Text className="text-white font-medium">Follow</Text>
                                </TouchableOpacity>
                            </TouchableOpacity>

                            {/* Description */}
                            {vod.description && (
                                <View className="p-4 border-b border-gray-100">
                                    <Text className="text-gray-700">{vod.description}</Text>
                                </View>
                            )}

                            {/* Comments Header */}
                            <View className="px-4 pt-4 pb-2">
                                <Text className="font-bold text-gray-900">Comments ({comments.length})</Text>
                            </View>
                        </View>
                    }
                    ListEmptyComponent={
                        <View className="py-8 items-center">
                            <MessageCircle size={32} color="#D1D5DB" />
                            <Text className="text-gray-400 mt-2">No comments yet</Text>
                        </View>
                    }
                />

                {/* Comment Input */}
                <View className="flex-row items-center px-4 py-3 border-t border-gray-100 bg-white">
                    <TextInput
                        className="flex-1 bg-gray-100 rounded-full px-4 py-2 mr-2"
                        placeholder="Add a comment..."
                        placeholderTextColor="#9CA3AF"
                        value={newComment}
                        onChangeText={setNewComment}
                    />
                    <TouchableOpacity
                        className={`w-10 h-10 rounded-full items-center justify-center ${newComment.trim() ? 'bg-indigo-600' : 'bg-gray-200'}`}
                        onPress={handlePostComment}
                        disabled={!newComment.trim() || posting}
                    >
                        {posting ? (
                            <ActivityIndicator size="small" color="#fff" />
                        ) : (
                            <Send size={18} color={newComment.trim() ? '#fff' : '#9CA3AF'} />
                        )}
                    </TouchableOpacity>
                </View>
            </KeyboardAvoidingView>
        </SafeAreaView>
    );
}
