import React, { useState, useEffect, useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, TextInput, RefreshControl, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Search, BookOpen, Clock, BarChart3, GraduationCap } from 'lucide-react-native';
import { lmsService } from '@/domain/lms/logic/lms.service';
import { CourseWithProgress } from '@/domain/lms/types/lms';
import { NotificationBell } from '@/domain/notification/components';

type LevelFilter = 'all' | 'beginner' | 'intermediate' | 'advanced';

export default function CourseBrowserScreen() {
    const router = useRouter();
    const [courses, setCourses] = useState<CourseWithProgress[]>([]);
    const [loading, setLoading] = useState(true);
    const [refreshing, setRefreshing] = useState(false);
    const [search, setSearch] = useState('');
    const [level, setLevel] = useState<LevelFilter>('all');

    const fetchCourses = useCallback(async () => {
        try {
            const params: { level?: string; search?: string } = {};
            if (level !== 'all') params.level = level;
            if (search.trim()) params.search = search.trim();

            const result = await lmsService.getCourses(params);
            setCourses(result.courses);
        } catch (error) {
            console.error('Failed to fetch courses:', error);
        } finally {
            setLoading(false);
            setRefreshing(false);
        }
    }, [level, search]);

    useEffect(() => {
        fetchCourses();
    }, [level]);

    useEffect(() => {
        const timer = setTimeout(() => {
            if (!loading) fetchCourses();
        }, 500);
        return () => clearTimeout(timer);
    }, [search]);

    const handleRefresh = () => {
        setRefreshing(true);
        fetchCourses();
    };

    const getLevelColor = (courseLevel: string) => {
        switch (courseLevel) {
            case 'beginner': return { bg: 'bg-green-100', text: 'text-green-700' };
            case 'intermediate': return { bg: 'bg-yellow-100', text: 'text-yellow-700' };
            case 'advanced': return { bg: 'bg-red-100', text: 'text-red-700' };
            default: return { bg: 'bg-gray-100', text: 'text-gray-700' };
        }
    };

    const renderCourse = ({ item }: { item: CourseWithProgress }) => {
        const levelColors = getLevelColor(item.level);
        const isEnrolled = !!item.enrollment;
        const progress = item.enrollment?.progress || 0;

        return (
            <TouchableOpacity
                className="bg-white rounded-xl shadow-sm overflow-hidden mb-4"
                onPress={() => router.push(`/courses/${item.id}` as never)}
                activeOpacity={0.7}
            >
                <Image
                    source={{ uri: item.thumbnail || 'https://via.placeholder.com/400x200' }}
                    className="w-full h-36"
                    resizeMode="cover"
                />

                {/* Progress overlay for enrolled courses */}
                {isEnrolled && progress > 0 && (
                    <View className="absolute top-0 left-0 right-0 h-1 bg-gray-200">
                        <View
                            className="h-full bg-indigo-500"
                            style={{ width: `${progress}%` }}
                        />
                    </View>
                )}

                <View className="p-4">
                    <View className="flex-row items-center mb-2">
                        <View className={`px-2 py-1 rounded-full ${levelColors.bg} mr-2`}>
                            <Text className={`text-xs font-semibold ${levelColors.text} capitalize`}>
                                {item.level}
                            </Text>
                        </View>
                        {isEnrolled && (
                            <View className="px-2 py-1 rounded-full bg-indigo-100">
                                <Text className="text-xs font-semibold text-indigo-700">
                                    {progress}% complete
                                </Text>
                            </View>
                        )}
                    </View>

                    <Text className="text-lg font-bold text-gray-900 mb-1" numberOfLines={2}>
                        {item.title}
                    </Text>

                    <Text className="text-gray-500 text-sm mb-3" numberOfLines={2}>
                        {item.description}
                    </Text>

                    <View className="flex-row items-center justify-between">
                        <View className="flex-row items-center">
                            <Clock size={14} color="#6B7280" />
                            <Text className="text-gray-500 text-sm ml-1">{item.duration} min</Text>
                            {item.lessons_count && (
                                <>
                                    <BookOpen size={14} color="#6B7280" className="ml-3" />
                                    <Text className="text-gray-500 text-sm ml-1">{item.lessons_count} lessons</Text>
                                </>
                            )}
                        </View>
                        <Text className="text-indigo-600 font-bold">
                            {item.price === 0 ? 'Free' : `₹${item.price}`}
                        </Text>
                    </View>
                </View>
            </TouchableOpacity>
        );
    };

    const FilterButton = ({ value, label }: { value: LevelFilter; label: string }) => (
        <TouchableOpacity
            className={`px-4 py-2 rounded-full mr-2 ${level === value ? 'bg-indigo-600' : 'bg-gray-100'}`}
            onPress={() => setLevel(value)}
        >
            <Text className={level === value ? 'text-white font-medium' : 'text-gray-600'}>
                {label}
            </Text>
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
            <View className="flex-row items-center justify-between px-4 py-3 bg-white border-b border-gray-100">
                <View>
                    <Text className="text-2xl font-bold text-gray-900">Courses</Text>
                    <Text className="text-gray-500">{courses.length} available</Text>
                </View>
                <View className="flex-row items-center">
                    <TouchableOpacity
                        onPress={() => router.push('/courses/my-learning' as never)}
                        className="p-2 mr-1"
                    >
                        <GraduationCap size={24} color="#4F46E5" />
                    </TouchableOpacity>
                    <NotificationBell color="#374151" />
                </View>
            </View>

            {/* Search */}
            <View className="px-4 py-3 bg-white border-b border-gray-100">
                <View className="flex-row items-center bg-gray-100 rounded-xl px-4 py-3">
                    <Search size={20} color="#9CA3AF" />
                    <TextInput
                        className="flex-1 ml-3 text-base text-gray-900"
                        placeholder="Search courses..."
                        placeholderTextColor="#9CA3AF"
                        value={search}
                        onChangeText={setSearch}
                    />
                </View>
            </View>

            {/* Level Filters */}
            <View className="px-4 py-3 bg-white border-b border-gray-100">
                <View className="flex-row">
                    <FilterButton value="all" label="All Levels" />
                    <FilterButton value="beginner" label="Beginner" />
                    <FilterButton value="intermediate" label="Intermediate" />
                    <FilterButton value="advanced" label="Advanced" />
                </View>
            </View>

            {/* Course List */}
            <FlatList
                data={courses}
                renderItem={renderCourse}
                keyExtractor={(item) => item.id}
                contentContainerStyle={{ padding: 16 }}
                refreshControl={
                    <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
                }
                ListEmptyComponent={
                    <View className="items-center justify-center py-20">
                        <BookOpen size={48} color="#D1D5DB" />
                        <Text className="text-gray-500 mt-4 text-center">No courses found</Text>
                        <Text className="text-gray-400 text-sm">Try adjusting your filters</Text>
                    </View>
                }
            />
        </SafeAreaView>
    );
}
