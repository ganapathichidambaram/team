import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { formatDate } from '../utils/dateUtils';

const SnapshotDropdown = ({ onSnapshotSelect, category = 'all', timeframe }) => {
  const [snapshots, setSnapshots] = useState([]);
  const [loading, setLoading] = useState(false);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    if (isOpen) {
      fetchSnapshots();
    }
  }, [isOpen]);

  const fetchSnapshots = async () => {
    try {
      setLoading(true);
      const response = await axios.get('/api/v1/target/snapshots');
      const allSnapshots = response.data.snapshots || [];

      // Filter snapshots based on category
      let filteredSnapshots = allSnapshots;
      if (category === 'features') {
        filteredSnapshots = allSnapshots.filter(s => s.includes('target_features_') || s.includes('focus_features_') || s.includes('all_features_'));
      } else if (category === 'team_backlog') {
        filteredSnapshots = allSnapshots.filter(s => s.includes('team_backlog_'));
      }

      // Further narrow by timeframe to exact snapshot types (today/this_week/this_month)
      if (timeframe === 'today' || timeframe === 'this_week' || timeframe === 'this_month') {
        if (category === 'team_backlog') {
          const pref = `team_backlog_${timeframe}_`;
          filteredSnapshots = filteredSnapshots.filter(s => s.startsWith(pref));
        } else if (category === 'features') {
          const prefNew = `target_features_${timeframe}_`;
          const prefOld = `focus_features_${timeframe}_`;
          filteredSnapshots = filteredSnapshots.filter(s => s.startsWith(prefNew) || s.startsWith(prefOld));
        }
      }

      setSnapshots(filteredSnapshots);
    } catch (err) {
      console.error('Error fetching snapshots:', err);
    } finally {
      setLoading(false);
    }
  };

  // Using imported formatDate utility instead of local function

  const getSnapshotTypeLabel = (type) => {
    if (type.startsWith('team_backlog_')) {
      const sub = type.replace('team_backlog_', '');
      if (sub === 'today') return 'Team Backlog - Today';
      if (sub === 'this_week') return 'Team Backlog - This Week';
      if (sub === 'this_month') return 'Team Backlog - This Month';
      return 'Team Backlog';
    }
    if (type.startsWith('target_features_')) {
      const sub = type.replace('target_features_', '');
      if (sub === 'today') return 'Target Features - Today';
      if (sub === 'this_week') return 'Target Features - This Week';
      if (sub === 'this_month') return 'Target Features - This Month';
      return 'Target Features';
    }
    if (type === 'focus_features') return 'Focus Features';
    if (type === 'all_features') return 'All Features';
    if (type === 'today') return 'Today';
    if (type === 'this_week') return 'This Week';
    if (type === 'this_month') return 'This Month';
    return type;
  };

  const parseSnapshotName = (snapshot) => {
    const base = snapshot.endsWith('.csv') ? snapshot.slice(0, -4) : snapshot;
    const idx = base.lastIndexOf('_');
    if (idx === -1) return { type: base, date: '' };
    return { type: base.slice(0, idx), date: base.slice(idx + 1) };
  };

  const handleSnapshotSelect = (snapshot) => {
    onSnapshotSelect(snapshot);
    setIsOpen(false);
  };

  return (
    <div className="relative">
      <button
        onClick={() => setIsOpen(!isOpen)}
        className="inline-flex items-center px-2 py-1 border border-gray-300 rounded text-xs font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-1 focus:ring-blue-500"
      >
        <svg className="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        Past snapshots
        <svg className="w-3 h-3 ml-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {isOpen && (
        <div className="absolute right-0 mt-1 w-44 bg-white rounded shadow-lg z-50 border border-gray-200 sm:right-0 sm:left-auto left-0">
          <div className="py-1">
            {loading ? (
              <div className="px-3 py-1.5 text-xs text-gray-500">Loading...</div>
            ) : snapshots.length === 0 ? (
              <div className="px-3 py-1.5 text-xs text-gray-500">No snapshots</div>
            ) : (
              <div className="max-h-36 overflow-y-auto">
                {snapshots.map((snapshot) => {
                  const { /* type, */ date } = parseSnapshotName(snapshot);
                  return (
                    <button
                      key={snapshot}
                      onClick={() => handleSnapshotSelect(snapshot)}
                      className="w-full text-left px-3 py-1 text-xs text-gray-700 hover:bg-gray-100 focus:bg-gray-100 focus:outline-none"
                    >
                      {formatDate(date)}
                    </button>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

export default SnapshotDropdown;
