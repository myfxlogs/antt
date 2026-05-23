import { useState, useEffect } from 'react';
import { Layout, Menu, Avatar, Dropdown, Drawer } from 'antd';
import {
  IconWorld,
  IconHelpCircle,
  IconUserCircle,
  IconLogout,
  IconSettings,
  IconChartLine,
  IconHome,
  IconMenu2,
  IconBrain,
  IconHistory,
  IconList,
} from '@tabler/icons-react';
import { useNavigate, useLocation, Outlet } from 'react-router-dom';
import { isFeatureEnabled, type FeatureToken } from '@/config/features';
import { useAuth } from '@/hooks/useAuth';
import NotificationCenter from '@/components/notification/NotificationCenter';
import ContentContainer from '@/components/layout/ContentContainer';
import { PRIMARY_GRADIENT } from '@/components/common/GradientButton';
import { useTranslation } from 'react-i18next';
import i18n, { normalizeLanguage, setLanguage, type SupportedLanguage } from '@/i18n';

const { Header, Content } = Layout;

const BRAND_GRADIENT = PRIMARY_GRADIENT;

const STRATEGY_HUB_MENU = '__strategy_hub__' as const;

const menuKeys = {
  dashboard: '/',
  ai: '/ai',
  strategies: '/strategy/workspace',
  experiments: '/strategy/experiments',
  assets: '/strategy/assets',
  research: '/research',
  logs: '/logs',
} as const;

const VITE_MENU_MODE = import.meta.env.VITE_MENU_MODE || 'full';

/** Sidebar path → feature token (must match backend ANTTRADER_DISABLED_FEATURES). */
const menuPathFeature: Partial<Record<string, FeatureToken | typeof STRATEGY_HUB_MENU>> = {
  [menuKeys.ai]: 'ai',
  [menuKeys.strategies]: STRATEGY_HUB_MENU,
  [menuKeys.experiments]: 'strategy_experiment',
  [menuKeys.assets]: 'strategy_asset',
  [menuKeys.logs]: 'log',
};

const languages: { key: SupportedLanguage; labelKey: string }[] = [
  { key: 'zh-cn', labelKey: 'language.simplifiedChinese' },
  { key: 'zh-tw', labelKey: 'language.traditionalChinese' },
  { key: 'en', labelKey: 'language.english' },
  { key: 'ja', labelKey: 'language.japanese' },
  { key: 'vi', labelKey: 'language.vietnamese' },
];

export default function MainLayout() {
  const [drawerVisible, setDrawerVisible] = useState(false);
  const { t } = useTranslation();
  const [language, setLanguageState] = useState<SupportedLanguage>(normalizeLanguage(i18n.language));
  const [isMobile, setIsMobile] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { user, logout } = useAuth();

  const adminRoles = ['super_admin', 'operation', 'customer_service', 'audit'];
  const isAdmin = user?.role && adminRoles.includes(user.role);

  useEffect(() => {
    const handler = (lng: string) => setLanguageState(normalizeLanguage(lng));
    i18n.on('languageChanged', handler);
    return () => {
      i18n.off('languageChanged', handler);
    };
  }, []);

  const allMenuItems = [
    { key: menuKeys.dashboard, icon: <IconHome size={20} stroke={1.5} />, label: t('menu.dashboard') },
    {
      key: menuKeys.ai,
      icon: <IconBrain size={20} stroke={1.5} />,
      label: t('menu.aiAssistant'),
    },
    { key: menuKeys.strategies, icon: <IconList size={20} stroke={1.5} />, label: t('menu.strategies') },
    { key: menuKeys.research, icon: <IconBrain size={20} stroke={1.5} />, label: t('menu.research') },
    { key: menuKeys.logs, icon: <IconHistory size={20} stroke={1.5} />, label: t('menu.logs') },
  ];

  const menuItemsByFeature = allMenuItems.filter(item => {
    const f = menuPathFeature[item.key];
    if (!f) {
      return true;
    }
    if (f === STRATEGY_HUB_MENU) {
      return (
        isFeatureEnabled('strategy') ||
        isFeatureEnabled('strategy_experiment') ||
        isFeatureEnabled('market_regime') ||
        isFeatureEnabled('strategy_asset')
      );
    }
    return isFeatureEnabled(f);
  });

  const menuItems =
    VITE_MENU_MODE === 'simple'
      ? menuItemsByFeature.filter(item => item.key === '/')
      : menuItemsByFeature;

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 992);
    };
    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  const userMenuItems = [
    { key: 'profile', icon: <IconUserCircle size={18} stroke={1.5} />, label: t('topbar.profile') },
    { key: 'settings', icon: <IconSettings size={18} stroke={1.5} />, label: t('topbar.settings') },
    ...(isAdmin
      ? [{ type: 'divider' as const }, { key: 'admin', icon: <IconChartLine size={18} stroke={1.5} />, label: t('topbar.switchToAdmin') }]
      : []),
    { type: 'divider' as const },
    { key: 'logout', icon: <IconLogout size={18} stroke={1.5} />, label: t('topbar.logout'), danger: true },
  ];

  const handleUserMenuClick = ({ key }: { key: string }) => {
    if (key === 'logout') {
      logout();
    } else if (key === 'admin') {
      navigate('/admin');
    }
  };

  const handleLanguageChange = ({ key }: { key: string }) => {
    const lng = normalizeLanguage(key);
    setLanguageState(lng);
    setLanguage(lng);
  };

  const handleMenuClick = (key: string) => {
    navigate(key);
    setDrawerVisible(false);
  };

  const languageMenu = {
    items: languages.map(lang => ({
      key: lang.key,
      label: t(lang.labelKey),
      icon: language === lang.key ? <span style={{ color: '#D4AF37' }}>✓</span> : null,
    })),
    onClick: handleLanguageChange,
    selectedKeys: [language],
  };

  const sidebarSelectedKey = (() => {
    const p = location.pathname;
    if (
      p.startsWith('/strategy/workspace') ||
      p.startsWith('/strategy/templates') ||
      p.startsWith('/strategy/experiments') ||
      p.startsWith('/strategy/assets') ||
      p.startsWith('/strategy/market-regime') ||
      p.startsWith('/strategy/schedules') ||
      p === '/strategy'
    ) {
      return menuKeys.strategies;
    }
    if (p.startsWith('/research')) {
      return menuKeys.research;
    }
    return location.pathname;
  })();

  const menuContent = (
    <Menu
      mode="inline"
      selectedKeys={[sidebarSelectedKey]}
      items={menuItems}
      onClick={({ key }) => handleMenuClick(key)}
      style={{ background: 'transparent', border: 'none' }}
    />
  );

  return (
    <Layout className="min-h-screen" style={{ background: '#F5F7F9' }}>
      {/* Mobile drawer shell */}
      <Drawer
        placement="left"
        open={drawerVisible}
        onClose={() => setDrawerVisible(false)}
        closable={false}
        styles={{
          body: { padding: 0 },
          header: { display: 'none' },
          wrapper: { width: '280px' },
        }}
        style={{ background: '#FFFFFF' }}
      >
        <div className="h-16 flex items-center justify-center" style={{ borderBottom: '1px solid rgba(0, 0, 0, 0.08)' }}>
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl flex items-center justify-center" style={{ background: BRAND_GRADIENT }}>
              <IconChartLine size={22} stroke={2} color="#FFFFFF" />
            </div>
            <span className="font-bold text-lg text-gradient" style={{ fontFamily: 'Poppins, sans-serif' }}>{t('app.name')}</span>
          </div>
        </div>
        {menuContent}
        <div className="absolute bottom-0 left-0 right-0 p-4" style={{ borderTop: '1px solid rgba(0, 0, 0, 0.08)' }}>
          <Dropdown
            menu={languageMenu}
            placement="topLeft"
            trigger={['click']}
          >
            <div className="flex items-center gap-2 p-3 rounded-lg cursor-pointer" style={{ background: '#F5F7F9' }}>
              <IconWorld size={18} stroke={1.5} />
              <span style={{ color: '#141D22' }}>{t(languages.find(l => l.key === language)?.labelKey || 'language.english')}</span>
            </div>
          </Dropdown>
        </div>
      </Drawer>

      {/* Desktop sidebar */}
      {!isMobile && (
        <Layout.Sider 
          trigger={null} 
          style={{ 
            background: '#FFFFFF', 
            borderRight: '1px solid rgba(0, 0, 0, 0.08)',
            width: 240,
            minWidth: 240,
            maxWidth: 240,
            position: 'fixed',
            left: 0,
            top: 0,
            bottom: 0,
          }}
          width={240}
        >
          <div className="h-16 flex items-center justify-center" style={{ borderBottom: '1px solid rgba(0, 0, 0, 0.08)' }}>
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl flex items-center justify-center" style={{ background: BRAND_GRADIENT }}>
                <IconChartLine size={22} stroke={2} color="#FFFFFF" />
              </div>
              <span className="font-bold text-lg text-gradient" style={{ fontFamily: 'Poppins, sans-serif' }}>{t('app.name')}</span>
            </div>
          </div>
          {menuContent}
        </Layout.Sider>
      )}

      <Layout style={{ background: 'transparent', marginLeft: isMobile ? 0 : 240 }}>
        <Header 
          className="px-4 sm:px-6 flex items-center justify-between h-14 sm:h-16" 
          style={{ 
            background: 'rgba(255, 255, 255, 0.95)', 
            backdropFilter: 'blur(12px)',
            borderBottom: '1px solid rgba(0, 0, 0, 0.08)',
            position: 'fixed',
            top: 0,
            left: isMobile ? 0 : 240,
            right: 0,
            zIndex: 100,
          }}
        >
          <div className="flex items-center gap-2">
            {isMobile && (
              <button
                onClick={() => setDrawerVisible(true)}
                className="p-2 rounded-lg transition-colors"
                style={{ color: '#5A6B75' }}
              >
                <IconMenu2 size={22} stroke={1.5} />
              </button>
            )}
            {!isMobile && (
              <div className="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-lg" style={{ background: '#F5F7F9', border: '1px solid rgba(0, 0, 0, 0.08)' }}>
                <div className="w-2 h-2 rounded-full" style={{ background: '#00A651', animation: 'pulse 2s infinite' }} />
                <span className="text-sm" style={{ color: '#5A6B75' }}>{t('topbar.systemOk')}</span>
              </div>
            )}
          </div>
          
          <div className="flex items-center gap-1 sm:gap-3">
            {isMobile && (
              <div className="flex items-center gap-2 px-2 py-1 rounded-lg" style={{ background: '#F5F7F9' }}>
                <div className="w-2 h-2 rounded-full" style={{ background: '#00A651' }} />
              </div>
            )}
            
            <Dropdown
              menu={languageMenu}
              placement="bottomRight"
              trigger={['click']}
            >
              <button
                className="p-2 rounded-lg transition-colors"
                style={{ color: '#5A6B75' }}
              >
                <IconWorld size={20} stroke={1.5} />
              </button>
            </Dropdown>
            
            <NotificationCenter />
            
            {!isMobile && (
              <button
                className="p-2 rounded-lg transition-colors"
                style={{ color: '#5A6B75' }}
              >
                <IconHelpCircle size={20} stroke={1.5} />
              </button>
            )}
            
            <Dropdown
              menu={{ items: userMenuItems, onClick: handleUserMenuClick }}
              placement="bottomRight"
            >
              <div className="flex items-center cursor-pointer gap-2 px-2 py-1 rounded-lg transition-colors">
                <Avatar 
                  icon={<IconUserCircle size={22} stroke={1.5} />} 
                  style={{ background: BRAND_GRADIENT }}
                  size="small"
                />
                {!isMobile && (
                  <div className="hidden sm:block">
                    <div className="text-sm font-medium" style={{ color: '#141D22' }}>{user?.nickname || user?.email?.split('@')[0] || t('topbar.user')}</div>
                  </div>
                )}
              </div>
            </Dropdown>
          </div>
        </Header>
        
        <Content 
          className="p-4 sm:p-6" 
          style={{ 
            marginTop: isMobile ? 56 : 64,
            minHeight: 'calc(100vh - 64px)',
            overflow: 'auto',
          }}
        >
          <ContentContainer>
            <Outlet />
          </ContentContainer>
        </Content>
      </Layout>
    </Layout>
  );
}
