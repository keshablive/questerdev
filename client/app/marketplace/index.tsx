import React from 'react';
import { View, Text, FlatList, TouchableOpacity, Image, TextInput, ScrollView, ActivityIndicator } from 'react-native';
import { useRouter } from 'expo-router';
import { useProducts, useCart } from '@/domain/marketplace/hooks/useMarketplace';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Search, ShoppingCart, Package, Heart, Store } from 'lucide-react-native';
import { Product } from '@/domain/marketplace/types/marketplace';
import { NotificationBell } from '@/domain/notification/components';

export default function MarketplaceScreen() {
    const router = useRouter();
    const {
        products,
        loading,
        loadingMore,
        hasMore,
        meta,
        search,
        category,
        setSearch,
        setCategory,
        loadMore,
        refetch
    } = useProducts();
    const { cart } = useCart();

    const categories = ['All', 'Merchandise', 'Digital', 'Software', 'Services'];

    const renderItem = ({ item }: { item: Product }) => (
        <TouchableOpacity
            className="flex-1 m-2 bg-white rounded-xl shadow-sm overflow-hidden"
            onPress={() => router.push(`/marketplace/${item.id}` as never)}
        >
            <Image
                source={{ uri: item.images?.[0] || 'https://via.placeholder.com/150' }}
                className="w-full h-40 bg-gray-200"
                resizeMode="cover"
            />
            <View className="p-3">
                <Text className="text-xs text-blue-600 font-semibold mb-1 uppercase">{item.category}</Text>
                <Text className="text-base font-bold text-gray-900 mb-1" numberOfLines={1}>{item.title}</Text>
                <View className="flex-row items-center justify-between">
                    <Text className="text-lg font-bold text-green-600">
                        {item.currency === 'COIN' ? `🪙 ${item.price}` : `₹${(item.price / 100).toFixed(2)}`}
                    </Text>
                    {item.stock <= 0 && (
                        <Text className="text-xs text-red-500 font-bold bg-red-100 px-2 py-1 rounded">OUT OF STOCK</Text>
                    )}
                </View>
            </View>
        </TouchableOpacity>
    );

    const renderFooter = () => {
        if (!loadingMore) return null;
        return (
            <View className="py-4 items-center">
                <ActivityIndicator color="#4F46E5" />
                <Text className="text-gray-400 text-sm mt-2">Loading more...</Text>
            </View>
        );
    };

    return (
        <SafeAreaView className="flex-1 bg-gray-50">
            {/* Header */}
            <View className="flex-row items-center justify-between px-4 py-3 bg-white shadow-sm z-10">
                <Text className="text-2xl font-bold text-gray-800">Marketplace</Text>
                <View className="flex-row items-center">
                    {/* Notifications */}
                    <NotificationBell color="#374151" />
                    {/* My Orders */}
                    <TouchableOpacity onPress={() => router.push('/marketplace/orders' as never)} className="p-2 mr-1">
                        <Package size={24} color="#374151" />
                    </TouchableOpacity>
                    {/* Wishlist */}
                    <TouchableOpacity onPress={() => router.push('/marketplace/wishlist' as never)} className="p-2 mr-1">
                        <Heart size={24} color="#EF4444" />
                    </TouchableOpacity>
                    {/* Seller Dashboard */}
                    <TouchableOpacity onPress={() => router.push('/marketplace/seller' as never)} className="p-2 mr-1">
                        <Store size={24} color="#4F46E5" />
                    </TouchableOpacity>
                    {/* Cart */}
                    <TouchableOpacity onPress={() => router.push('/marketplace/cart' as never)} className="relative p-2">
                        <ShoppingCart size={24} color="#374151" />
                        {cart?.total_items ? (
                            <View className="absolute top-0 right-0 bg-red-500 rounded-full w-5 h-5 items-center justify-center">
                                <Text className="text-white text-xs font-bold">{cart.total_items}</Text>
                            </View>
                        ) : null}
                    </TouchableOpacity>
                </View>
            </View>

            {/* Search & Filter */}
            <View className="px-4 py-4 space-y-4">
                <View className="flex-row items-center bg-white rounded-lg px-3 py-2 border border-gray-200">
                    <Search size={20} color="#9CA3AF" />
                    <TextInput
                        className="flex-1 ml-2 text-base text-gray-800"
                        placeholder="Search products..."
                        value={search}
                        onChangeText={setSearch}
                        returnKeyType="search"
                    />
                    {search.length > 0 && (
                        <TouchableOpacity onPress={() => setSearch('')}>
                            <Text className="text-gray-400">✕</Text>
                        </TouchableOpacity>
                    )}
                </View>
                <ScrollView horizontal showsHorizontalScrollIndicator={false} className="space-x-2">
                    {categories.map((cat) => (
                        <TouchableOpacity
                            key={cat}
                            onPress={() => setCategory(cat === 'All' ? undefined : cat)}
                            className={`px-4 py-2 rounded-full border ${category === (cat === 'All' ? undefined : cat) || (cat === 'All' && !category) ? 'bg-blue-600 border-blue-600' : 'bg-white border-gray-300'}`}
                        >
                            <Text className={`${category === (cat === 'All' ? undefined : cat) || (cat === 'All' && !category) ? 'text-white' : 'text-gray-700'} font-medium`}>
                                {cat}
                            </Text>
                        </TouchableOpacity>
                    ))}
                </ScrollView>
            </View>

            {/* Results count */}
            {meta && (
                <View className="px-4 pb-2">
                    <Text className="text-gray-500 text-sm">
                        {meta.total} product{meta.total !== 1 ? 's' : ''} found
                    </Text>
                </View>
            )}

            {/* Grid with Infinite Scroll */}
            <FlatList
                data={products}
                renderItem={renderItem}
                keyExtractor={item => item.id}
                numColumns={2}
                contentContainerStyle={{ padding: 8, paddingBottom: 100 }}
                columnWrapperStyle={{ justifyContent: 'space-between' }}
                refreshing={loading}
                onRefresh={refetch}
                onEndReached={loadMore}
                onEndReachedThreshold={0.5}
                ListFooterComponent={renderFooter}
                ListEmptyComponent={
                    !loading ? (
                        <View className="items-center justify-center py-20">
                            <Text className="text-gray-500 text-lg">No products found</Text>
                            {search && (
                                <TouchableOpacity onPress={() => setSearch('')} className="mt-4">
                                    <Text className="text-blue-600">Clear search</Text>
                                </TouchableOpacity>
                            )}
                        </View>
                    ) : null
                }
            />
        </SafeAreaView>
    );
}
