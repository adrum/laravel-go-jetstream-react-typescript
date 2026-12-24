import React from 'react';
import Welcome from '@/Components/Welcome';
import AppLayout from '@/Layouts/AppLayout';

export default function Dashboard() {
  return (
    <AppLayout
      title="Dashboard"
      renderHeader={() => (
        <h2 className="text-xl leading-tight font-semibold text-gray-800 dark:text-gray-200">
          Dashboard
        </h2>
      )}
    >
      <div className="py-12">
        <div className="mx-auto max-w-7xl sm:px-6 lg:px-8">
          <div className="overflow-hidden bg-white shadow-xl sm:rounded-lg dark:bg-gray-800">
            <Welcome />
          </div>
        </div>
      </div>
    </AppLayout>
  );
}
