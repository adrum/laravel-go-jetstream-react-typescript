import './bootstrap';
import '../css/app.css';

import { createInertiaApp } from '@inertiajs/react';
import { initializeTheme } from '@/Hooks/useAppearance';

const appName = import.meta.env.VITE_APP_NAME || 'Laravel';

void createInertiaApp({
  pages: './pages',
  serverHead: true,
  title: (title) => `${title} - ${appName}`,
  progress: {
    color: '#4B5563',
  },
});

initializeTheme();
