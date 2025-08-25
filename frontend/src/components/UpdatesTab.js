import React, { useEffect, useState } from 'react';
import axios from 'axios';
import Table from './Table';
import { formatDate, formatDateLabel, formatTimeSpent } from '../utils/dateUtils'; // Import formatTimeSpent

const UPDATES_HEADERS = [
  { key: 'date_of_update', label: 'Date of Update' },
  { key: 'source', label: 'Source' },
  { key: 'key', label: 'Key' },
  { key: 'summary', label: 'Title' },
  { key: 'status', label: 'Status' },
  { key: 'assignee', label: 'Assignee' },
  { key: 'time_spent', label: 'Time Spent' }, // Changed to time_spent
  { key: 'progress', label: 'Progress' },
  { key: 'comment', label: 'Comments' }
];

const UpdatesTab = () => {
  const [updates, setUpdates] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [view, setView] = useState('today');
  const [start, setStart] = useState('');
  const [end, setEnd] = useState('');
  const [source, setSource] = useState('');
  const [assignee, setAssignee] = useState('');
  const [key, setKey] = useState('');
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [totalItems, setTotalItems] = useState(0);
  const [availableAssignees, setAvailableAssignees] = useState([]);
  const [worklogLoading, setWorklogLoading] = useState(false);
  const [worklogMessage, setWorklogMessage] = useState('');

  const fetchUpdates = async () => {
    setLoading(true);
    try {
      const params = {};

      // Handle different view types
      if (view === 'today') {
        params.period = 'daily';
      } else if (view === 'this_week') {
        params.period = 'weekly';
      } else if (view === 'this_month') {
        // Calculate this month's start and end
        const now = new Date();
        const startOfMonth = new Date(now.getFullYear(), now.getMonth(), 1);
        const endOfMonth = new Date(now.getFullYear(), now.getMonth() + 1, 0);
        params.start = startOfMonth.toISOString().split('T')[0];
        params.end = endOfMonth.toISOString().split('T')[0];
      } else if (view === 'custom' && start && end) {
        params.start = start;
        params.end = end;
      }

      if (source) params.source = source;
      if (assignee) params.assignee = assignee;
      if (key) params.key = key;

      const res = await axios.get('/api/v1/updates', { params });
      const updatesData = res.data?.updates || [];
      setUpdates(updatesData);
      setTotalItems(updatesData.length);

      // Extract unique assignees for dropdown
      const assignees = [...new Set(updatesData.map(u => u.assignee).filter(Boolean))];
      setAvailableAssignees(assignees);
    } catch (e) {
      setError(e.response?.data?.error || 'Failed to load updates');
    }
    finally {
      setLoading(false);
    }
  };

  // New function to fetch worklog data from JIRA
  const fetchWorklogData = async (period = 'today', username = '') => {
    setWorklogLoading(true);
    setWorklogMessage('');

    try {
      const params = { period };
      if (username) params.username = username;

      const response = await axios.get('/api/v1/updates/worklogs', { params });

      if (response.data.status === 'success') {
        const found = typeof response.data.worklogs_found === 'number' ? response.data.worklogs_found : 0;
        setWorklogMessage(`Successfully retrieved and stored ${found} worklog entries from JIRA for ${period}`);
        // Set source to 'worklog' before refreshing updates
        setSource('worklog');
        await fetchUpdates();
      }
      else {
        setWorklogMessage('Failed to retrieve worklog data');
      }
    }
    catch (error) {
      console.error('Error fetching worklog data:', error);
      setWorklogMessage(`Error: ${error.response?.data?.message || error.message}`);
    }
    finally {
      setWorklogLoading(false);
    }
  };

  useEffect(() => {
    fetchUpdates();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [view, source, assignee, key, start, end]);

  const onApplyCustom = () => {
    if (view !== 'custom') return;
    if (!start || !end) return;
    fetchUpdates();
  };

  const getDateRangeLabel = () => {
    const now = new Date();
    switch (view) {
      case 'today':
        return `Today (${formatDateLabel(now)})`;
      case 'this_week':
        const startOfWeek = new Date(now);
        startOfWeek.setDate(now.getDate() - now.getDay() + 1);
        const endOfWeek = new Date(startOfWeek);
        endOfWeek.setDate(startOfWeek.getDate() + 6);
        return `This Week (${formatDateLabel(startOfWeek)} - ${formatDateLabel(endOfWeek)})`;
      case 'this_month':
        return `This Month (${now.toLocaleDateString('en-US', { month: 'long', year: 'numeric' })})`;
      case 'custom':
        return `${start} to ${end}`;
      default:
        return '';
    }
  };

  if (loading) return <div className="p-8 text-center text-gray-500">Loading updates...</div>;
  if (error) return <div className="p-8 text-center text-red-600">{error}</div>;

  return (
    <div className="space-y-1">
      {/* Date Range Display */}
      <div className="bg-blue-50 border border-blue-200 rounded py-0.5 px-2">
        <div className="text-xs text-blue-800 font-medium">
          📅 {getDateRangeLabel()}
        </div>
      </div>

      {/* Filters */}
      <div className="bg-white p-1 rounded shadow-sm border border-gray-200">
        <div className="flex flex-wrap items-end gap-1">
          {/* View Filter */}
          <div className="space-y-0 min-w-[110px]">
            <label className="block text-xs font-medium text-gray-700">Time Period:</label>
            <select
              value={view}
              onChange={(e) => setView(e.target.value)}
              className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
            >
              <option value="today">Today</option>
              <option value="this_week">This Week</option>
              <option value="this_month">This Month</option>
              <option value="custom">Custom Range</option>
            </select>
          </div>

          {/* Source Filter */}
          <div className="space-y-0 min-w-[110px]">
            <label className="block text-xs font-medium text-gray-700">Source:</label>
            <select
              value={source}
              onChange={(e) => setSource(e.target.value)}
              className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
            >
              <option value="">All Sources</option>
              <option value="features">Features</option>
              <option value="team_backlog">Team Backlog</option>
              <option value="worklog">Worklog</option>
            </select>
          </div>

          {/* Assignee Filter */}
          <div className="space-y-0 min-w-[110px]">
            <label className="block text-xs font-medium text-gray-700">Assignee:</label>
            <select
              value={assignee}
              onChange={(e) => setAssignee(e.target.value)}
              className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
            >
              <option value="">All Assignees</option>
              {availableAssignees.map((assigneeName) => (
                <option key={assigneeName} value={assigneeName}>
                  {assigneeName}
                </option>
              ))}
            </select>
          </div>

          {/* Issue Key Filter */}
          <div className="space-y-0 min-w-[110px]">
            <label className="block text-xs font-medium text-gray-700">Issue Key:</label>
            <input
              value={key}
              onChange={(e) => setKey(e.target.value)}
              placeholder="e.g., KUB-123"
              className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
            />
          </div>

          {/* Custom Date Range - Inline when custom is selected */}
          {view === 'custom' && (
            <>
              <div className="space-y-0 min-w-[110px]">
                <label className="block text-xs font-medium text-gray-700">Start Date:</label>
                <input
                  type="date"
                  className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
                  value={start}
                  onChange={(e) => setStart(e.target.value)}
                />
              </div>
              <div className="space-y-0 min-w-[110px]">
                <label className="block text-xs font-medium text-gray-700">End Date:</label>
                <input
                  type="date"
                  className="w-full px-1.5 py-0.5 border border-gray-300 rounded text-xs focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
                  value={end}
                  onChange={(e) => setEnd(e.target.value)}
                />
              </div>
              <button
                onClick={onApplyCustom}
                disabled={!start || !end}
                className="px-3 py-1 bg-blue-600 text-white text-xs rounded hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Apply
              </button>
            </>
          )}
          {/* Manual Search trigger for non-custom views */}
          {view !== 'custom' && (
            <button
              onClick={fetchUpdates}
              className="ml-auto px-3 py-1 bg-blue-600 text-white text-xs rounded hover:bg-blue-700"
            >
              Search
            </button>
          )}
        </div>
      </div>

      {/* Worklog Actions */}
      <div className="bg-green-50 border border-green-200 rounded p-2">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-medium text-green-800">📊 JIRA Worklog:</span>
          <button
            onClick={() => fetchWorklogData('today')}
            disabled={worklogLoading}
            className="px-3 py-1 bg-green-600 text-white text-xs rounded hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {worklogLoading ? 'Loading...' : 'Pull Today'}
          </button>
          <button
            onClick={() => fetchWorklogData('this_week')}
            disabled={worklogLoading}
            className="px-3 py-1 bg-green-600 text-white text-xs rounded hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {worklogLoading ? 'Loading...' : 'Pull This Week'}
          </button>
          <button
            onClick={() => fetchWorklogData('this_month')}
            disabled={worklogLoading}
            className="px-3 py-1 bg-green-600 text-white text-xs rounded hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {worklogLoading ? 'Loading...' : 'Pull This Month'}
          </button>
        </div>

        {/* Worklog Message */}
        {worklogMessage && (
          <div className={`mt-2 p-2 rounded text-xs ${
            worklogMessage.includes('Error')
              ? 'bg-red-100 text-red-800 border border-red-200'
              : 'bg-green-100 text-green-800 border border-green-200'
          }`}>
            {worklogMessage}
          </div>
        )}
      </div>


      {/* Results Table */}
      <Table
        items={updates.map(u => ({
          date_of_update: formatDate(u.timestamp),
          source: u.source,
          key: u.key,
          summary: u.summary,
          status: u.status,
          assignee: u.assignee,
          time_spent: formatTimeSpent(u.time_spent), // Use formatTimeSpent
          progress: typeof u.progress_percent === 'number' ? `${u.progress_percent}%` : '-',
          comment: u.comment
        }))}
        headers={UPDATES_HEADERS}
        page={currentPage}
        pageSize={pageSize}
        total={totalItems}
        onPageChange={setCurrentPage}
        onPageSizeChange={setPageSize}
      />
    </div>
  );
};

export default UpdatesTab;