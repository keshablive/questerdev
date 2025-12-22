import React, { useEffect } from 'react';
import { View, Text, ScrollView, TouchableOpacity, Image, RefreshControl } from 'react-native';
import { useRouter } from 'expo-router';
import { useStreaming } from '@/domain/streaming/hooks/useStreaming';
import { Video, Calendar, PlusCircle } from 'lucide-react-native';

export default function StreamingScreen() {
    const router = useRouter();
    const {
        liveStreams,
        vods,
        streamer,
        loading,
        fetchLiveStreams,
        fetchVODs,
        checkStreamerStatus
    } = useStreaming();

    useEffect(() => {
        loadData();
    }, []);

    const loadData = async () => {
        await Promise.all([
            fetchLiveStreams(),
            fetchVODs(),
            checkStreamerStatus()
        ]);
    };

    return (
        <ScrollView
            className="flex-1 bg-white"
            refreshControl={<RefreshControl refreshing={loading} onRefresh={loadData} />}
        >
            {/* Header */}
            <View className="flex-row justify-between items-center p-4 border-b border-gray-100">
                <Text className="text-2xl font-bold text-gray-900">Live & VOD</Text>
                {streamer?.status === 'approved' ? (
                    <TouchableOpacity
                        className="bg-indigo-600 px-4 py-2 rounded-full flex-row items-center"
                        onPress={() => router.push('/streaming/go-live')}
                    >
                        <PlusCircle size={20} color="white" className="mr-2" />
                        <Text className="text-white font-medium">Go Live</Text>
                    </TouchableOpacity>
                ) : (
                    <TouchableOpacity
                        className="bg-gray-900 px-4 py-2 rounded-md"
                        onPress={() => router.push('/streaming/go-live')}
                    >
                        <Text className="text-white font-bold">Become a Streamer</Text>
                    </TouchableOpacity>
                )}
            </View>

            {/* Live Section */}
            <View className="p-4">
                <View className="flex-row items-center mb-4">
                    <View className="w-2 h-2 rounded-full bg-red-500 mr-2" />
                    <Text className="text-lg font-bold">Live Now</Text>
                </View>

                {liveStreams.length === 0 ? (
                    <View className="h-40 bg-gray-50 rounded-xl items-center justify-center border-dashed border-2 border-gray-200">
                        <Text className="text-gray-400">No active streams</Text>
                    </View>
                ) : (
                    <ScrollView horizontal showsHorizontalScrollIndicator={false}>
                        {liveStreams.map((stream) => (
                            <TouchableOpacity
                                key={stream.id}
                                className="mr-4 w-64 bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden"
                                onPress={() => router.push(`/streaming/${stream.id}`)}
                            >
                                <View className="relative">
                                    <Image
                                        source={{ uri: stream.thumbnail || 'https://via.placeholder.com/300x169' }}
                                        className="w-full h-36"
                                        resizeMode="cover"
                                    />
                                    <View className="absolute top-2 left-2 bg-red-600 px-2 py-0.5 rounded flex-row items-center">
                                        <Text className="text-white text-xs font-bold">LIVE</Text>
                                    </View>
                                    <View className="absolute bottom-2 right-2 bg-black/60 px-2 py-0.5 rounded">
                                        <Text className="text-white text-xs">{stream.viewer_count} viewers</Text>
                                    </View>
                                </View>
                                <View className="p-3">
                                    <Text numberOfLines={1} className="font-bold text-base mb-1">{stream.title}</Text>
                                    <Text numberOfLines={2} className="text-gray-500 text-sm">{stream.description}</Text>
                                </View>
                            </TouchableOpacity>
                        ))}
                    </ScrollView>
                )}
            </View>

            {/* VOD Section */}
            <View className="p-4 pt-0">
                <Text className="text-lg font-bold mb-4">Recent VODs</Text>
                {vods.length === 0 ? (
                    <View className="h-20 bg-gray-50 rounded-xl items-center justify-center">
                        <Text className="text-gray-400">No VODs available</Text>
                    </View>
                ) : (
                    <View>
                        {vods.map((vod) => (
                            <TouchableOpacity
                                key={vod.id}
                                className="flex-row mb-4 bg-white p-2 rounded-xl shadow-sm border border-gray-100"
                                onPress={() => router.push(`/streaming/${vod.id}?type=vod`)}
                            >
                                <View className="relative">
                                    <Image
                                        source={{ uri: vod.thumbnail || 'https://via.placeholder.com/150' }}
                                        className="w-32 h-20 rounded-lg"
                                    />
                                    <View className="absolute bottom-1 right-1 bg-black/70 px-1 rounded">
                                        <Text className="text-white text-[10px]">{Math.floor(vod.duration / 60)}m</Text>
                                    </View>
                                </View>
                                <View className="flex-1 ml-3 justify-center">
                                    <Text numberOfLines={2} className="font-bold text-gray-800 mb-1">{vod.title}</Text>
                                    <Text className="text-gray-500 text-xs">{vod.view_count} views • {new Date(vod.created_at).toLocaleDateString()}</Text>
                                </View>
                            </TouchableOpacity>
                        ))}
                    </View>
                )}
            </View>
        </ScrollView>
    );
}
