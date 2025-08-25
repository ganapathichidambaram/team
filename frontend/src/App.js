import React, { useState, useEffect } from 'react';
import FeaturesTab from './components/FeaturesTab';
import TeamBacklogTab from './components/TeamBacklogTab';
import UpdatesTab from './components/UpdatesTab';
import SnapshotsTab from './components/SnapshotsTab';

function App() {
  const [activeTab, setActiveTab] = useState('features');

  // Handle hash-based navigation
  useEffect(() => {
    const hash = window.location.hash.replace('#', '');
    if (hash && ['features', 'team-backlog', 'updates', 'snapshots'].includes(hash)) {
      setActiveTab(hash);
    }
  }, []);

  const tabs = [
    { id: 'features', name: 'Features', component: FeaturesTab },
    { id: 'team-backlog', name: 'Team Backlog', component: TeamBacklogTab },
    { id: 'updates', name: 'Updates', component: UpdatesTab },
    { id: 'snapshots', name: 'Snapshots', component: SnapshotsTab }
  ];

  const ActiveComponent = tabs.find(tab => tab.id === activeTab)?.component;

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      {/* <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center py-2">
            <h1 className="text-2xl font-bold text-gray-900">
              JIRA Dashboard
            </h1>
          </div>
        </div>
      </header> */}

      {/* Navigation Tabs */}
      <div className="bg-white border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <nav className="flex space-x-4">
            {tabs.map((tab) => (
                          <button
              key={tab.id}
              onClick={() => {
                setActiveTab(tab.id);
                window.location.hash = tab.id;
              }}
              className={`py-1 px-1 border-b-2 font-medium text-xs transition-colors duration-200 ${
                  activeTab === tab.id
                    ? 'border-blue-500 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab.name}
              </button>
            ))}
          </nav>
        </div>
      </div>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto py-1 sm:px-6 lg:px-8">
        <div className="px-2 py-1 sm:px-0">
          {ActiveComponent && <ActiveComponent />}
        </div>
      </main>
    </div>
  );
}

export default App;