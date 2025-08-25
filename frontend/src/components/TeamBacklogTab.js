import React, { useState, useEffect } from 'react';
import axios from 'axios';
import Table from './Table';
import SnapshotDropdown from './SnapshotDropdown';

const FOCUS_TABS = [
  { key: 'this_week', label: "This Week's Target" },
  { key: 'today', label: "Today's Target" },
  { key: 'this_month', label: "This Month's Target" },
  { key: 'backlog', label: 'Backlog' }
];

const TeamBacklogTab = () => {
  const [activeTab, setActiveTab] = useState('this_week');
  const [backlog, setBacklog] = useState([]);
  const [target, setTarget] = useState({ today: [], this_week: [], this_month: [] });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [totalItems, setTotalItems] = useState(0);
  const [activeUpdateKey, setActiveUpdateKey] = useState(null);
  const [updateComment, setUpdateComment] = useState('');
  const [submitting, setSubmitting] = useState(false);

  // Snapshot view state
  const [snapshotActive, setSnapshotActive] = useState(false);
  const [snapshotName, setSnapshotName] = useState('');
  const [snapshotItems, setSnapshotItems] = useState([]);

  useEffect(() => {
    const fetchAll = async () => {
      setLoading(true);
      setError(null);
      try {
        const [backlogRes, targetRes] = await Promise.all([
          axios.get('/api/v1/jira/team-backlog'),
          axios.get('/api/v1/target')
        ]);
        setBacklog(backlogRes.data.issues || []);
        setTarget({
          today: (targetRes.data.backlog.today || []),
          this_week: (targetRes.data.backlog.this_week || []),
          this_month: (targetRes.data.backlog.this_month || [])
        });
        setTotalItems(
          activeTab === 'backlog'
            ? (backlogRes.data.total || backlogRes.data.issues.length)
            : (targetRes.data.backlog[activeTab]?.length || 0)
        );
      } catch (e) {
        setError(e.response?.data?.error || 'Failed to load backlog data');
      } finally {
        setLoading(false);
      }
    };
    fetchAll();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeTab]);

  const items = snapshotActive ? snapshotItems : (activeTab === 'backlog' ? backlog : target[activeTab] || []);

  // Helpers for snapshot selection
  const parseSnapshotName = (snapshot) => {
    const base = snapshot.endsWith('.csv') ? snapshot.slice(0, -4) : snapshot;
    const idx = base.lastIndexOf('_');
    if (idx === -1) return { type: base, date: '' };
    return { type: base.slice(0, idx), date: base.slice(idx + 1) };
  };

  const getSnapshotTypeLabel = (type) => {
    if (type.startsWith('team_backlog_')) {
      const sub = type.replace('team_backlog_', '');
      if (sub === 'today') return 'Team Backlog - Today';
      if (sub === 'this_week') return 'Team Backlog - This Week';
      if (sub === 'this_month') return 'Team Backlog - This Month';
      return 'Team Backlog';
    }
    return type;
  };

  const handleSnapshotSelect = async (snapshot) => {
    try {
      setLoading(true);
      const { type, date } = parseSnapshotName(snapshot);
      const res = await axios.get(`/api/v1/target/snapshot/${encodeURIComponent(type)}/${date}`, { responseType: 'text' });
      const text = res.data || '';
      const lines = text.split('\n').filter(l => l.trim());
      if (lines.length === 0) {
        setSnapshotItems([]);
      } else {
        const headers = lines[0].split(',').map(h => h.trim());
        const rows = lines.slice(1).map(line => {
          const values = line.split(',');
          const row = {};
          headers.forEach((h, i) => { row[h] = (values[i] || '').trim(); });
          return row;
        });
        // Only backlog rows
        const backRows = rows.filter(r => (r.source || '').toLowerCase() === 'backlog');
        const mapped = backRows.map(r => ({
          key: r.key,
          summary: r.summary,
          status: r.status,
          priority: r.priority,
          issue_type: r.issue_type,
          assignee: r.assignee,
          custom_fields: {
            target_start: r.target_start || '',
            target_end: r.target_end || ''
          },
          progress_percent: r.progress_percent ? Number(r.progress_percent) : 0
        }));
        setSnapshotItems(mapped);
        setTotalItems(mapped.length);
        setCurrentPage(1);
      }
      setSnapshotActive(true);
      setSnapshotName(snapshot);
    } catch (err) {
      setSnapshotActive(false);
    } finally {
      setLoading(false);
    }
  };

  const clearSnapshot = () => {
    setSnapshotActive(false);
    setSnapshotName('');
    setSnapshotItems([]);
    setTotalItems(activeTab === 'backlog' ? (backlog.length) : ((target[activeTab] || []).length));
  };

  const handleAddUpdate = (issue) => {
    setActiveUpdateKey(issue.key);
    setUpdateComment('');
  };
  const handleCancelUpdate = () => {
    setActiveUpdateKey(null);
    setUpdateComment('');
  };
  const handleSubmitUpdate = async (issue) => {
    if (!updateComment.trim()) return;
    setSubmitting(true);
    try {
      const payload = {
        source: 'team_backlog',
        key: issue.key,
        summary: issue.summary || '',
        status: issue.status || '',
        priority: issue.priority || '',
        issue_type: issue.issue_type || '',
        assignee: issue.assignee?.display_name || '',
        due: issue.due ? new Date(issue.due).toISOString() : undefined,
        created: issue.created ? new Date(issue.created).toISOString() : undefined,
        progress_percent: typeof issue.progress?.percent === 'number' ? issue.progress.percent : undefined,
        comment: updateComment.trim(),
      };
      await axios.post('/api/v1/updates', payload);
      handleCancelUpdate();
    } catch (e) {
      // handle error
    } finally {
      setSubmitting(false);
    }
  };

    const handleExportData = async () => {
    // Only allow export for target tabs, not for 'backlog' tab
    if (activeTab === 'backlog') {
      alert('Save button is only available for target tabs');
      return;
    }

    // Check if there's data to export
    if (!items || items.length === 0) {
      alert('No data available to save');
      return;
    }

    try {
      const today = new Date().toISOString().split('T')[0];
      const type = `team_backlog_${activeTab}`;

      const payload = {
        type,
        date: today,
        features: [],
        backlog: items.map(item => ({
          key: item.key,
          summary: item.summary || '',
          status: item.status || '',
          priority: item.priority || '',
          issue_type: item.issue_type || '',
          assignee: item.assignee?.display_name || item.assignee || '',
          target_start: item.custom_fields?.target_start || '',
          target_end: item.custom_fields?.target_end || '',
          progress_percent: typeof item.progress?.percent === 'number' ? item.progress.percent : (typeof item.progress_percent === 'number' ? item.progress_percent : 0)
        }))
      };

      const response = await axios.post('/api/v1/target/snapshot', payload);
      if (response.data.status === 'snapshot stored') {
        alert('Snapshot saved successfully!');
      } else {
        alert('Snapshot saved but with unexpected response');
      }
    } catch (error) {
      console.error('Error saving snapshot:', error);
      const errorMessage = error.response?.data?.message || error.response?.data?.error || 'Failed to save snapshot';
      alert(`Error: ${errorMessage}`);
    }
  };

  if (loading) return <div className="p-8 text-center text-gray-500">Loading...</div>;
  if (error) return <div className="p-8 text-center text-red-600">{error}</div>;

  return (
    <div>
      <div className="border-b border-gray-200 mb-2">
        <nav className="flex space-x-2" aria-label="Backlog Target Tabs">
          {FOCUS_TABS.map(tab => (
            <button
              key={tab.key}
              onClick={() => { setActiveTab(tab.key); setCurrentPage(1); }}
              className={`py-0.5 px-1 border-b-2 font-medium text-xs transition-colors duration-200 ${
                activeTab === tab.key
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* Save Button and Snapshot Dropdown */}
      <div className="mb-2 flex flex-col sm:flex-row justify-between items-start sm:items-center space-y-2 sm:space-y-0 sm:space-x-4">
        {/* Save Button - Left Side */}
        <div className="w-full sm:w-auto order-2 sm:order-1">
          {(activeTab === 'this_month' || activeTab === 'this_week' || activeTab === 'today') && items && items.length > 0 && (
            <button
              onClick={handleExportData}
              className="inline-flex items-center justify-center px-2 py-1 text-xs font-medium rounded-md text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-1 focus:ring-offset-1 focus:ring-green-500 transition-colors"
            >
              Save
            </button>
          )}
        </div>

        {/* Snapshot Dropdown - Right Side */}
        <div className="w-full sm:w-auto flex items-center space-x-2 order-1 sm:order-2">
          {(activeTab === 'this_month' || activeTab === 'this_week' || activeTab === 'today') && (
            <>
              <span className="text-sm text-gray-600 whitespace-nowrap">View:</span>
              <div className="relative flex-1 sm:flex-none">
                <SnapshotDropdown
                  category="team_backlog"
                  timeframe={activeTab}
                  onSnapshotSelect={handleSnapshotSelect}
                />
              </div>
            </>
          )}
        </div>
      </div>

      {snapshotActive && (
        <div className="mb-2 flex items-center justify-between bg-yellow-50 border border-yellow-200 text-yellow-800 px-2 py-1 rounded">
          <div className="text-xs truncate">
            Viewing snapshot: <span className="font-medium">{getSnapshotTypeLabel(parseSnapshotName(snapshotName).type)}</span> • {parseSnapshotName(snapshotName).date}
          </div>
          <button onClick={clearSnapshot} className="text-[11px] px-2 py-0.5 bg-yellow-100 hover:bg-yellow-200 rounded">Clear</button>
        </div>
      )}

      <Table
        items={items}
        page={currentPage}
        pageSize={pageSize}
        total={totalItems}
        onPageChange={setCurrentPage}
        onPageSizeChange={setPageSize}
        addUpdateAction={(issue) =>
          activeUpdateKey === issue.key ? (
            <div className="space-y-2">
              <textarea
                className="w-64 sm:w-80 lg:w-96 border border-gray-300 rounded p-2 text-sm"
                rows={2}
                placeholder="Add a brief status update..."
                value={updateComment}
                onChange={(e) => setUpdateComment(e.target.value)}
              />
              <div className="space-x-2">
                <button
                  onClick={() => handleSubmitUpdate(issue)}
                  disabled={submitting || !updateComment.trim()}
                  className="inline-flex items-center px-3 py-1.5 rounded bg-blue-600 text-white text-sm disabled:opacity-50"
                >
                  {submitting ? 'Saving...' : 'Save'}
                </button>
                <button
                  onClick={handleCancelUpdate}
                  className="inline-flex items-center px-3 py-1.5 rounded border border-gray-300 text-sm"
                >
                  Cancel
                </button>
              </div>
            </div>
          ) : (
            <button
              onClick={() => handleAddUpdate(issue)}
              className="text-blue-600 hover:text-blue-800 text-sm"
            >
              Add Update
            </button>
          )
        }
      />
    </div>
  );
};

export default TeamBacklogTab;
