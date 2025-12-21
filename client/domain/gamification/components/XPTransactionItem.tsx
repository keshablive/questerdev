import React, { memo } from 'react';
import { View, Text } from 'react-native';
import { Target, BookOpen, Award, CheckCircle, Zap } from 'lucide-react-native';
import { XPTransactionItemProps, getSourceIconConfig } from '@/domain/gamification/types/gamification';
import { formatDate, formatTime } from '@/core/lib/utils';

// Icon components for each source type
const SOURCE_ICON_COMPONENTS: Record<string, React.ComponentType<{ size: number; color: string }>> = {
    quest: Target,
    lesson: BookOpen,
    badge: Award,
    assessment: CheckCircle,
    default: Zap,
};

function getSourceIcon(sourceType: string) {
    return SOURCE_ICON_COMPONENTS[sourceType.toLowerCase()] || SOURCE_ICON_COMPONENTS.default;
}

/**
 * XP transaction history item component
 * Shows source icon, reason, time, and XP amount
 * Includes optional date header
 */
export const XPTransactionItem = memo(function XPTransactionItem({
    transaction,
    showDate
}: XPTransactionItemProps) {
    const sourceConfig = getSourceIconConfig(transaction.source_type);
    const IconComponent = getSourceIcon(transaction.source_type);

    return (
        <View>
            {showDate && (
                <View className="px-4 py-2 bg-gray-50">
                    <Text className="text-gray-500 font-medium">
                        {formatDate(transaction.created_at)}
                    </Text>
                </View>
            )}
            <View className="flex-row items-center px-4 py-3 bg-white">
                <View
                    className="w-10 h-10 rounded-full items-center justify-center"
                    style={{ backgroundColor: sourceConfig.bg }}
                >
                    <IconComponent size={20} color={sourceConfig.color} />
                </View>
                <View className="flex-1 ml-3">
                    <Text className="font-medium text-gray-900">{transaction.reason}</Text>
                    <Text className="text-gray-400 text-xs">
                        {formatTime(transaction.created_at)}
                    </Text>
                </View>
                <View className="items-end">
                    <Text className={`font-bold ${transaction.amount >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                        {transaction.amount >= 0 ? '+' : ''}{transaction.amount} XP
                    </Text>
                </View>
            </View>
        </View>
    );
});
