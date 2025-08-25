import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { formatDate } from '../utils/dateUtils';

const SnapshotsTab = () => {
  const [snapshots, setSnapshots] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedSnapshot, setSelectedSnapshot] = useState(null);
  const [snapshotData, setSnapshotData] = useState(null);
  const [viewingSnapshot, setViewingSnapshot] = useState(false);
  const [activeCategory, setActiveCategory] = useState('all');

  useEffect(() => {
    fetchSnapshots();
  }, []);

  const fetchSnapshots = async () => {
    try {
      setLoading(true);
      const response = await axios.get('/api/v1/target/snapshots');
      setSnapshots(response.data.snapshots || []);
    } catch (err) {
      setError('Failed to load snapshots');
      console.error('Error fetching snapshots:', err);
    } finally {
      setLoading(false);
    }
  };

  const getFilteredSnapshots = () => {
    if (activeCategory === 'all') return snapshots;
    if (activeCategory === 'features') {
      return snapshots.filter(s => s.includes('target_features_'));
    }
    if (activeCategory === 'team_backlog') {
      return snapshots.filter(s => s.includes('team_backlog_'));
    }
    return snapshots;
  };

  const parseSnapshotName = (snapshotName) => {
    const base = snapshotName.endsWith('.csv') ? snapshotName.slice(0, -4) : snapshotName;
    const idx = base.lastIndexOf('_');
    if (idx === -1) return { type: base, date: '' };
    return { type: base.slice(0, idx), date: base.slice(idx + 1) };
  };

  const viewSnapshot = async (snapshotName) => {
    try {
      setViewingSnapshot(true);
      const { type, date } = parseSnapshotName(snapshotName);
      const response = await axios.get(`/api/v1/target/snapshot/${encodeURIComponent(type)}/${date}`, {
        responseType: 'text'
      });

      // Parse CSV data
      const lines = response.data.split('\n');
      const headers = lines[0].split(',');
      const data = lines.slice(1).filter(line => line.trim()).map(line => {
        const values = line.split(',');
        const row = {};
        headers.forEach((header, index) => {
          row[header.trim()] = values[index]?.trim() || '';
        });
        return row;
      });

      setSnapshotData({
        name: snapshotName,
        type,
        date,
        data,
        headers
      });
      setSelectedSnapshot(snapshotName);
    } catch (err) {
      setError('Failed to load snapshot data');
      console.error('Error viewing snapshot:', err);
    } finally {
      setViewingSnapshot(false);
    }
  };

  const downloadSnapshot = async (snapshotName) => {
    try {
      const { type, date } = parseSnapshotName(snapshotName);
      const response = await axios.get(`/api/v1/target/snapshot/${encodeURIComponent(type)}/${date}`, {
        responseType: 'blob'
      });

      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', snapshotName);
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.URL.revokeObjectURL(url);
    } catch (err) {
      setError('Failed to download snapshot');
      console.error('Error downloading snapshot:', err);
    }
  };

  // Using imported formatDate utility instead of local function

  const getSnapshotTypeLabel = (type) => {
    if (type.startsWith('team_backlog_')) {
      const sub = type.replace('team_backlog_', '');
      if (sub === 'today') return 'Team Backlog - Today';
      if (sub === 'this_week') return 'Team Backlog - This Week';
      if (sub === 'this_month') return 'Team Backlog - This Month';
    }
    if (type.startsWith('target_features_')) {
      const sub = type.replace('target_features_', '');
      if (sub === 'today') return 'Target Features - Today';
      if (sub === 'this_week') return 'Target Features - This Week';
      if (sub === 'this_month') return 'Target Features - This Month';
      return 'Target Features';
    }
    // legacy focus removed from display label
    if (type === 'today') return 'Today';
    if (type === 'this_week') return 'This Week';
    if (type === 'this_month') return 'This Month';
    return type;
  };

  if (loading) return <div className="p-8 text-center text-gray-500">Loading snapshots...</div>;
  if (error) return <div className="p-8 text-center text-red-600">{error}</div>;

  const filteredSnapshots = getFilteredSnapshots();

  return (
    <div className="space-y-2">
      <div className="bg-white rounded border border-gray-200 p-1">
        <div className="flex items-center justify-between mb-1">
          <h2 className="text-sm font-semibold text-gray-900">Target Snapshots</h2>
          <div className="flex space-x-1">
            <button
              title="All"
              onClick={() => setActiveCategory('all')}
              className={`px-2 py-0.5 text-[11px] rounded ${
                activeCategory === 'all'
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
              }`}
            >
              All
            </button>
            <button
              title="Features"
              onClick={() => setActiveCategory('features')}
              className={`px-2 py-0.5 text-[11px] rounded ${
                activeCategory === 'features'
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
              }`}
            >
              Features
            </button>
            <button
              title="Team Backlog"
              onClick={() => setActiveCategory('team_backlog')}
              className={`px-2 py-0.5 text-[11px] rounded ${
                activeCategory === 'team_backlog'
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
              }`}
            >
              Team
            </button>
          </div>
        </div>

        {filteredSnapshots.length === 0 ? (
          <div className="text-center py-2 text-gray-500">
            <p className="text-xs">No snapshots for {activeCategory === 'all' ? 'any category' : activeCategory}.</p>
          </div>
        ) : (
          <div className="max-h-40 overflow-y-auto">
            <ul className="divide-y divide-gray-100">
              {filteredSnapshots.map((snapshot) => {
                const { type, date } = parseSnapshotName(snapshot);
                return (
                  <li key={snapshot} className="flex items-center justify-between py-1 px-1 text-xs">
                    <div className="min-w-0 flex-1 pr-2">
                      <div className="truncate text-gray-900">
                        {getSnapshotTypeLabel(type)}
                      </div>
                      <div className="text-[11px] text-gray-500">{formatDate(date)}</div>
                    </div>
                    <div className="flex items-center space-x-1">
                      <button
                        title="View"
                        onClick={() => viewSnapshot(snapshot)}
                        className="p-1 rounded hover:bg-gray-100 text-gray-600"
                      >
                        <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.477 0 8.268 2.943 9.542 7-1.274 4.057-5.065 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                        </svg>
                      </button>
                      <button
                        title="Download"
                        onClick={() => downloadSnapshot(snapshot)}
                        className="p-1 rounded hover:bg-gray-100 text-gray-600"
                      >
                        <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v2a2 2 0 002 2h12a2 2 0 002-2v-2M7 10l5 5m0 0l5-5m-5 5V4" />
                        </svg>
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>
          </div>
        )}
      </div>

      {/* Snapshot Data Viewer */}
      {selectedSnapshot && snapshotData && (
        <div className="bg-white rounded-lg shadow p-4">
          <div className="flex items-center justify-between mb-3">
            <h3 className="text-base font-semibold text-gray-900">
              {getSnapshotTypeLabel(snapshotData.type)} - {formatDate(snapshotData.date)}
            </h3>
            <button
              onClick={() => {
                setSelectedSnapshot(null);
                setSnapshotData(null);
              }}
              className="text-gray-400 hover:text-gray-600 p-1"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <div className="overflow-x-auto max-h-80">
            <table className="min-w-full divide-y divide-gray-200 text-xs">
              <thead className="bg-gray-50 sticky top-0">
                <tr>
                  {snapshotData.headers.map((header, index) => (
                    <th key={index} className="px-2 py-1.5 text-left font-medium text-gray-500 uppercase tracking-wider">
                      {header}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {snapshotData.data.map((row, rowIndex) => (
                  <tr key={rowIndex} className="hover:bg-gray-50">
                    {snapshotData.headers.map((header, colIndex) => (
                      <td key={colIndex} className="px-2 py-1.5 whitespace-nowrap text-gray-900">
                        {row[header] || '-'}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
};

export default SnapshotsTab;
