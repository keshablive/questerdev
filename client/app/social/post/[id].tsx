import React, { useState, useEffect, useRef } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, TextInput, ActivityIndicator, Alert, KeyboardAvoidingView, Platform } from 'react-native';
import { useRouter, useLocalSearchParams } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Heart, MessageCircle, Share2, Send, User, MoreHorizontal } from 'lucide-react-native';
import { socialService } from '@/domain/social/logic/social.service';
import { Post, Comment } from '@/domain/social/types/social';

export default function PostDetailScreen() {
    const router = useRouter();
    const { id } = useLocalSearchParams<{ id: string }>();
    const [post, setPost] = useState<Post | null>(null);
    const [comments, setComments] = useState<Comment[]>([]);
    const [loading, setLoading] = useState(true);
    const [newComment, setNewComment] = useState('');
    const [posting, setPosting] = useState(false);
    const inputRef = useRef<TextInput>(null);

    useEffect(() => {
        if (id) fetchData();
    }, [id]);

    const fetchData = async () => {
        try {
            const [postData, commentsData] = await Promise.all([
                socialService.getPost(id!),
                socialService.getComments(id!),
            ]);
            setPost(postData);
            setComments(commentsData);
        } catch (error) {
            console.error('Failed to fetch post:', error);
            Alert.alert('Error', 'Failed to load post');
        } finally {
            setLoading(false);
        }
    };

    const handleLike = async () => {
        if (!post) return;
        try {
            const result = await socialService.togglePostLike(post.id);
            setPost({ ...post, is_liked: result.is_liked, like_count: result.like_count });
        } catch (error) {
            console.error('Failed to toggle like:', error);
        }
    };

    const handleCommentLike = async (commentId: string) => {
        try {
            const result = await socialService.toggleCommentLike(commentId);
            setComments(prev => prev.map(c =>
                c.id === commentId
                    ? { ...c, is_liked: result.is_liked, like_count: result.like_count }
                    : c
            ));
        } catch (error) {
            console.error('Failed to toggle comment like:', error);
        }
    };

    const handlePostComment = async () => {
        if (!newComment.trim() || !post) return;

        setPosting(true);
        try {
            const comment = await socialService.createComment(post.id, { content: newComment.trim() });
            setComments(prev => [comment, ...prev]);
            setPost({ ...post, comment_count: post.comment_count + 1 });
            setNewComment('');
        } catch (error) {
            Alert.alert('Error', 'Failed to post comment');
        } finally {
            setPosting(false);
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
        if (diffMins < 60) return `${diffMins}m ago`;
        if (diffHours < 24) return `${diffHours}h ago`;
        if (diffDays < 7) return `${diffDays}d ago`;
        return date.toLocaleDateString();
    };

    const renderComment = ({ item }: { item: Comment }) => (
        <View className="flex-row px-4 py-3 border-b border-gray-50">
            <TouchableOpacity onPress={() => item.user && router.push(`/social/profile/${item.user.id}` as never)}>
                {item.user?.avatar_url ? (
                    <Image source={{ uri: item.user.avatar_url }} className="w-8 h-8 rounded-full" />
                ) : (
                    <View className="w-8 h-8 rounded-full bg-gray-100 items-center justify-center">
                        <User size={16} color="#9CA3AF" />
                    </View>
                )}
            </TouchableOpacity>
            <View className="flex-1 ml-3">
                <View className="flex-row items-center">
                    <Text className="font-bold text-gray-900">{item.user?.full_name || 'Anonymous'}</Text>
                    <Text className="text-gray-400 text-xs ml-2">{formatTimeAgo(item.created_at)}</Text>
                </View>
                <Text className="text-gray-700 mt-1">{item.content}</Text>
                <TouchableOpacity
                    className="flex-row items-center mt-2"
                    onPress={() => handleCommentLike(item.id)}
                >
                    <Heart
                        size={16}
                        color={item.is_liked ? '#EF4444' : '#9CA3AF'}
                        fill={item.is_liked ? '#EF4444' : 'transparent'}
                    />
                    {item.like_count > 0 && (
                        <Text className={`text-xs ml-1 ${item.is_liked ? 'text-red-500' : 'text-gray-400'}`}>
                            {item.like_count}
                        </Text>
                    )}
                </TouchableOpacity>
            </View>
        </View>
    );

    if (loading) {
        return (
            <SafeAreaView className="flex-1 bg-white items-center justify-center">
                <ActivityIndicator size="large" color="#4F46E5" />
            </SafeAreaView>
        );
    }

    if (!post) {
        return (
            <SafeAreaView className="flex-1 bg-white items-center justify-center">
                <Text className="text-gray-500">Post not found</Text>
            </SafeAreaView>
        );
    }

    return (
        <SafeAreaView className="flex-1 bg-white">
            <KeyboardAvoidingView
                className="flex-1"
                behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
            >
                {/* Header */}
                <View className="flex-row items-center px-4 py-3 border-b border-gray-100">
                    <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                        <ArrowLeft size={24} color="#111827" />
                    </TouchableOpacity>
                    <Text className="flex-1 text-lg font-bold text-gray-900 ml-2">Post</Text>
                </View>

                <FlatList
                    data={comments}
                    renderItem={renderComment}
                    keyExtractor={(item) => item.id}
                    ListHeaderComponent={
                        <View className="border-b border-gray-100">
                            {/* Post Author */}
                            <TouchableOpacity
                                className="flex-row items-center px-4 py-3"
                                onPress={() => post.user && router.push(`/social/profile/${post.user.id}` as never)}
                            >
                                {post.user?.avatar_url ? (
                                    <Image source={{ uri: post.user.avatar_url }} className="w-12 h-12 rounded-full" />
                                ) : (
                                    <View className="w-12 h-12 rounded-full bg-indigo-100 items-center justify-center">
                                        <User size={24} color="#4F46E5" />
                                    </View>
                                )}
                                <View className="flex-1 ml-3">
                                    <Text className="font-bold text-gray-900">{post.user?.full_name || 'Anonymous'}</Text>
                                    <Text className="text-gray-400 text-sm">{formatTimeAgo(post.created_at)}</Text>
                                </View>
                            </TouchableOpacity>

                            {/* Post Content */}
                            <Text className="px-4 text-gray-800 text-base leading-6">{post.content}</Text>

                            {/* Media */}
                            {post.media_urls && post.media_urls.length > 0 && (
                                <Image
                                    source={{ uri: post.media_urls[0] }}
                                    className="w-full h-80 mt-3"
                                    resizeMode="cover"
                                />
                            )}

                            {/* Stats */}
                            <View className="flex-row items-center px-4 py-3 border-t border-gray-100 mt-3">
                                <Text className="text-gray-500">{post.like_count} likes</Text>
                                <Text className="text-gray-500 ml-4">{post.comment_count} comments</Text>
                            </View>

                            {/* Actions */}
                            <View className="flex-row items-center px-4 py-3 border-t border-gray-100">
                                <TouchableOpacity className="flex-1 flex-row items-center justify-center" onPress={handleLike}>
                                    <Heart
                                        size={22}
                                        color={post.is_liked ? '#EF4444' : '#6B7280'}
                                        fill={post.is_liked ? '#EF4444' : 'transparent'}
                                    />
                                    <Text className={`ml-2 ${post.is_liked ? 'text-red-500' : 'text-gray-500'}`}>Like</Text>
                                </TouchableOpacity>
                                <TouchableOpacity
                                    className="flex-1 flex-row items-center justify-center"
                                    onPress={() => inputRef.current?.focus()}
                                >
                                    <MessageCircle size={22} color="#6B7280" />
                                    <Text className="text-gray-500 ml-2">Comment</Text>
                                </TouchableOpacity>
                                <TouchableOpacity className="flex-1 flex-row items-center justify-center">
                                    <Share2 size={20} color="#6B7280" />
                                    <Text className="text-gray-500 ml-2">Share</Text>
                                </TouchableOpacity>
                            </View>

                            {/* Comments Header */}
                            <View className="px-4 py-3 bg-gray-50 border-t border-gray-100">
                                <Text className="font-bold text-gray-900">Comments</Text>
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
                        ref={inputRef}
                        className="flex-1 bg-gray-100 rounded-full px-4 py-2 mr-2"
                        placeholder="Write a comment..."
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
