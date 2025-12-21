import React, { memo } from 'react';
import { View, Text, TouchableOpacity, Image } from 'react-native';
import { Award, Lock, CheckCircle } from 'lucide-react-native';
import { BadgeCardProps, getRarityColor } from '@/domain/gamification/types/gamification';

/**
 * Badge card component for displaying badges in a grid
 * Shows badge icon, name, rarity, description, and earned status
 */
export const BadgeCard = memo(function BadgeCard({ badge, onPress }: BadgeCardProps) {
    const rarity = getRarityColor(badge.rarity);

    return (
        <TouchableOpacity
            className={`w-[48%] bg-white rounded-2xl p-4 mb-3 items-center ${!badge.is_earned ? 'opacity-60' : ''}`}
            activeOpacity={0.7}
            onPress={onPress}
        >
            <View
                className="w-16 h-16 rounded-full items-center justify-center mb-3"
                style={{ backgroundColor: rarity.light }}
            >
                {badge.icon ? (
                    <Image source={{ uri: badge.icon }} className="w-10 h-10" resizeMode="contain" />
                ) : (
                    <Award size={32} color={rarity.bg} />
                )}
                {!badge.is_earned && (
                    <View className="absolute -bottom-1 -right-1 w-6 h-6 bg-gray-400 rounded-full items-center justify-center">
                        <Lock size={12} color="#fff" />
                    </View>
                )}
                {badge.is_earned && (
                    <View className="absolute -bottom-1 -right-1 w-6 h-6 bg-green-500 rounded-full items-center justify-center">
                        <CheckCircle size={12} color="#fff" />
                    </View>
                )}
            </View>

            <Text className="font-bold text-gray-900 text-center" numberOfLines={2}>
                {badge.name}
            </Text>

            <View
                className="px-2 py-0.5 rounded-full mt-1"
                style={{ backgroundColor: rarity.light }}
            >
                <Text className="text-xs capitalize" style={{ color: rarity.bg }}>
                    {badge.rarity || 'common'}
                </Text>
            </View>

            <Text className="text-gray-500 text-xs text-center mt-2" numberOfLines={2}>
                {badge.description}
            </Text>

            {badge.is_earned && badge.earned_at && (
                <Text className="text-green-600 text-xs mt-2">
                    Earned {new Date(badge.earned_at).toLocaleDateString()}
                </Text>
            )}
        </TouchableOpacity>
    );
});
