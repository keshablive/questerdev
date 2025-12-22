import React, { useState } from 'react';
import { View, Text, TextInput, TouchableOpacity, Image, ScrollView, ActivityIndicator, Alert, KeyboardAvoidingView, Platform } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ArrowLeft, Image as ImageIcon, X, Send } from 'lucide-react-native';
import { socialService } from '@/domain/social/logic/social.service';
import * as ImagePicker from 'expo-image-picker';

export default function CreatePostScreen() {
    const router = useRouter();
    const [content, setContent] = useState('');
    const [mediaUrls, setMediaUrls] = useState<string[]>([]);
    const [posting, setPosting] = useState(false);

    const handlePickImage = async () => {
        const permissionResult = await ImagePicker.requestMediaLibraryPermissionsAsync();
        if (!permissionResult.granted) {
            Alert.alert('Permission Required', 'Please allow access to your photos');
            return;
        }

        const result = await ImagePicker.launchImageLibraryAsync({
            mediaTypes: ImagePicker.MediaTypeOptions.Images,
            allowsMultipleSelection: true,
            quality: 0.8,
            selectionLimit: 4,
        });

        if (!result.canceled && result.assets) {
            const newUrls = result.assets.map(asset => asset.uri);
            setMediaUrls(prev => [...prev, ...newUrls].slice(0, 4));
        }
    };

    const handleRemoveImage = (index: number) => {
        setMediaUrls(prev => prev.filter((_, i) => i !== index));
    };

    const handlePost = async () => {
        if (!content.trim() && mediaUrls.length === 0) {
            Alert.alert('Empty Post', 'Please write something or add an image');
            return;
        }

        setPosting(true);
        try {
            await socialService.createPost({
                content: content.trim(),
                media_urls: mediaUrls.length > 0 ? mediaUrls : undefined,
            });
            router.back();
        } catch (error) {
            Alert.alert('Error', 'Failed to create post');
        } finally {
            setPosting(false);
        }
    };

    const canPost = content.trim().length > 0 || mediaUrls.length > 0;

    return (
        <SafeAreaView className="flex-1 bg-white">
            <KeyboardAvoidingView
                className="flex-1"
                behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
            >
                {/* Header */}
                <View className="flex-row items-center justify-between px-4 py-3 border-b border-gray-100">
                    <TouchableOpacity onPress={() => router.back()} className="p-2 -ml-2">
                        <ArrowLeft size={24} color="#111827" />
                    </TouchableOpacity>
                    <Text className="text-lg font-bold text-gray-900">Create Post</Text>
                    <TouchableOpacity
                        className={`px-4 py-2 rounded-full ${canPost ? 'bg-indigo-600' : 'bg-gray-200'}`}
                        onPress={handlePost}
                        disabled={!canPost || posting}
                    >
                        {posting ? (
                            <ActivityIndicator size="small" color="#fff" />
                        ) : (
                            <Text className={canPost ? 'text-white font-bold' : 'text-gray-400'}>Post</Text>
                        )}
                    </TouchableOpacity>
                </View>

                <ScrollView className="flex-1 p-4">
                    {/* Content Input */}
                    <TextInput
                        className="text-lg text-gray-900 min-h-[120px]"
                        placeholder="What's on your mind?"
                        placeholderTextColor="#9CA3AF"
                        multiline
                        value={content}
                        onChangeText={setContent}
                        autoFocus
                        textAlignVertical="top"
                    />

                    {/* Media Preview */}
                    {mediaUrls.length > 0 && (
                        <View className="flex-row flex-wrap mt-4">
                            {mediaUrls.map((url, index) => (
                                <View key={index} className="relative mr-2 mb-2">
                                    <Image
                                        source={{ uri: url }}
                                        className="w-24 h-24 rounded-xl"
                                    />
                                    <TouchableOpacity
                                        className="absolute -top-2 -right-2 w-6 h-6 bg-red-500 rounded-full items-center justify-center"
                                        onPress={() => handleRemoveImage(index)}
                                    >
                                        <X size={14} color="#fff" />
                                    </TouchableOpacity>
                                </View>
                            ))}
                        </View>
                    )}
                </ScrollView>

                {/* Bottom Toolbar */}
                <View className="flex-row items-center px-4 py-3 border-t border-gray-100">
                    <TouchableOpacity
                        className="flex-row items-center p-3 bg-gray-100 rounded-full"
                        onPress={handlePickImage}
                        disabled={mediaUrls.length >= 4}
                    >
                        <ImageIcon size={20} color={mediaUrls.length >= 4 ? '#9CA3AF' : '#4F46E5'} />
                        <Text className={`ml-2 ${mediaUrls.length >= 4 ? 'text-gray-400' : 'text-indigo-600'}`}>
                            Add Photo {mediaUrls.length > 0 ? `(${mediaUrls.length}/4)` : ''}
                        </Text>
                    </TouchableOpacity>
                </View>
            </KeyboardAvoidingView>
        </SafeAreaView>
    );
}
