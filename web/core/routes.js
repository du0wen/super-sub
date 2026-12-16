export const NAV_GROUPS = [
    {
        title: '总览与转换',
        items: [
            { id: 'overview', label: '总览', icon: 'dashboard' },
            { id: 'converter', label: '快速转换', icon: 'convert' },
        ],
    },
    {
        title: '资产与处理',
        items: [
            { id: 'subscriptions', label: '订阅管理', icon: 'database', requiresFull: true },
            { id: 'collections', label: '组合订阅', icon: 'layers', requiresFull: true },
            { id: 'scripts', label: '脚本管理', icon: 'code', requiresFull: true },
        ],
    },
    {
        title: '策略与分发',
        items: [
            { id: 'rulesets', label: '规则集管理', icon: 'list', requiresFull: true },
            { id: 'profiles', label: '规则方案', icon: 'shield', requiresFull: true },
            { id: 'shares', label: '分享链接', icon: 'share', requiresFull: true },
        ],
    },
    {
        title: '工具',
        items: [
            { id: 'lab', label: '规则与模板', icon: 'wrench' },
            { id: 'docs', label: '帮助文档', icon: 'book' },
        ],
    },
];
export const ALL_NAV_ITEMS = NAV_GROUPS.flatMap((g) => g.items);
