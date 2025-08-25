import React from 'react';
import { formatDate } from '../utils/dateUtils';

const DEFAULT_HEADERS = [
  { key: 'key', label: 'Key' },
  { key: 'summary', label: 'Summary' },
  { key: 'status', label: 'Status' },
  { key: 'priority', label: 'Priority' },
  { key: 'issue_type', label: 'Type' },
  { key: 'assignee', label: 'Assignee' },
  { key: 'target_start', label: 'Target Start' },
  { key: 'target_end', label: 'Target End' },
  { key: 'progress', label: 'Progress' },
];

const Table = ({
  items = [],
  headers = DEFAULT_HEADERS,
  page = 1,
  pageSize = 20,
  total = 0,
  onPageChange,
  onPageSizeChange,
  addUpdateAction,
  lastUpdateColumn
}) => {
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const pagedItems = items.slice((page - 1) * pageSize, page * pageSize);

  return (
    <div className="flex flex-col h-[70vh] min-h-[400px]">
      <div className="flex-1 overflow-auto">
        <table className="min-w-full divide-y divide-gray-200 text-xs">
          <thead className="bg-gray-50 sticky top-0 z-10">
            <tr>
              {headers.map((h, idx) => (
                <React.Fragment key={h.key}>
                  <th className="px-2 py-1 text-left font-medium text-gray-500 uppercase whitespace-nowrap">{h.label}</th>
                  {addUpdateAction && idx === 0 && (
                    <th className="px-2 py-1 text-left font-medium text-gray-500 uppercase whitespace-nowrap">Actions</th>
                  )}
                </React.Fragment>
              ))}
              {lastUpdateColumn && <th className="px-2 py-1 text-left font-medium text-gray-500 uppercase whitespace-nowrap">{lastUpdateColumn.label}</th>}
            </tr>
          </thead>
          <tbody className="bg-white divide-y divide-gray-200">
            {pagedItems.map((it, idx) => (
              <tr key={it.key || idx} className="hover:bg-gray-50">
                {headers.map((h, hIdx) => {
                  if (h.key === 'key') {
                    return (
                      <>
                        <td key={h.key} className="px-2 py-1 whitespace-nowrap">
                          <a
                            href={`${process.env.REACT_APP_JIRA_BROWSE_BASE || 'https://ibm-middleware.atlassian.net/browse/'}${it.key}`}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="text-blue-600 hover:text-blue-800 font-mono text-xs"
                          >
                            {it.key}
                          </a>
                        </td>
                        {addUpdateAction && (
                          <td className="px-2 py-1 whitespace-nowrap text-xs">{addUpdateAction(it)}</td>
                        )}
                      </>
                    );
                  }
                  if (h.key === 'assignee') {
                    return <td key={h.key} className="px-2 py-1 whitespace-nowrap text-xs text-gray-700">{it.assignee?.display_name || it.assignee || 'Unassigned'}</td>;
                  }
                  if (h.key === 'target_start') {
                    return <td key={h.key} className="px-2 py-1 whitespace-nowrap text-xs text-gray-700">{formatDate(it.custom_fields?.target_start)}</td>;
                  }
                  if (h.key === 'target_end') {
                    return <td key={h.key} className="px-2 py-1 whitespace-nowrap text-xs text-gray-700">{formatDate(it.custom_fields?.target_end)}</td>;
                  }
                  if (h.key === 'progress') {
                    return <td key={h.key} className="px-2 py-1 whitespace-nowrap text-xs text-gray-700">{typeof it.progress?.percent === 'number' ? `${it.progress.percent}%` : (typeof it.progress_percent === 'number' ? `${it.progress_percent}%` : '-')}</td>;
                  }
                  // Removed total_time_spent_hours rendering
                  return <td key={h.key} className="px-2 py-1 max-w-xs text-xs text-gray-900 truncate">{it[h.key]}</td>;
                })}
                {lastUpdateColumn && <td className="px-2 py-1 whitespace-nowrap text-xs">{lastUpdateColumn.render(it)}</td>}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {/* Pagination */}
      <div className="bg-white px-2 py-1 flex items-center justify-between border-t border-gray-200 sm:px-4 rounded-lg shadow-sm mt-0 text-xs">
        <div className="flex-1 flex justify-between sm:hidden">
          <button
            onClick={() => onPageChange(page - 1)}
            disabled={page === 1}
            className="relative inline-flex items-center px-2 py-1 border border-gray-300 text-xs font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Previous
          </button>
          <button
            onClick={() => onPageChange(page + 1)}
            disabled={page === totalPages}
            className="ml-2 relative inline-flex items-center px-2 py-1 border border-gray-300 text-xs font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Next
          </button>
        </div>
        <div className="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
          <div>
            <p className="text-xs text-gray-700">
              Page <span className="font-medium">{page}</span> of{' '}
              <span className="font-medium">{totalPages}</span>
              {' '}• Showing {(page - 1) * pageSize + 1}–{Math.min(page * pageSize, total)} of {total} items
            </p>
          </div>
          <div>
            <nav className="relative z-0 inline-flex rounded-md shadow-sm -space-x-px">
              <button
                onClick={() => onPageChange(page - 1)}
                disabled={page === 1}
                className="relative inline-flex items-center px-1 py-1 rounded-l-md border border-gray-300 bg-white text-xs font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <span className="sr-only">Previous</span>
                <svg className="h-4 w-4" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                  <path fillRule="evenodd" d="M12.707 5.293a1 1 0 010 1.414L9.414 10l3.293 3.293a1 1 0 01-1.414 1.414l-4-4a1 1 0 010-1.414l4-4a1 1 0 011.414 0z" clipRule="evenodd" />
                </svg>
              </button>
              {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
                const pageNum = Math.max(1, Math.min(totalPages - 4, page - 2)) + i;
                return (
                  <button
                    key={pageNum}
                    onClick={() => onPageChange(pageNum)}
                    className={`relative inline-flex items-center px-2 py-1 text-xs font-medium ${
                      pageNum === page
                        ? 'z-10 bg-blue-50 border-blue-500 text-blue-600'
                        : 'bg-white border-gray-300 text-gray-500 hover:bg-gray-50'
                    } border`}
                  >
                    {pageNum}
                  </button>
                );
              })}
              <button
                onClick={() => onPageChange(page + 1)}
                disabled={page === totalPages}
                className="relative inline-flex items-center px-1 py-1 rounded-r-md border border-gray-300 bg-white text-xs font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <span className="sr-only">Next</span>
                <svg className="h-4 w-4" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                  <path fillRule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clipRule="evenodd" />
                </svg>
              </button>
            </nav>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Table;