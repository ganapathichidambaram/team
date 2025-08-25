/**
 * Format date to dd-mm-yyyy format
 * @param {string|Date} dateInput - Date string or Date object
 * @returns {string} Formatted date string in dd-mm-yyyy format
 */
export const formatDate = (dateInput) => {
  if (!dateInput) return '-';

  try {
    const date = new Date(dateInput);

    // Check if date is valid
    if (isNaN(date.getTime())) return '-';

    const day = date.getDate().toString().padStart(2, '0');
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const year = date.getFullYear();

    return `${day}-${month}-${year}`;
  } catch (error) {
    return '-';
  }
};

/**
 * Format date to dd-mm-yyyy format for display labels
 * @param {string|Date} dateInput - Date string or Date object
 * @returns {string} Formatted date string in dd-mm-yyyy format
 */
export const formatDateLabel = (dateInput) => {
  if (!dateInput) return '-';

  try {
    const date = new Date(dateInput);

    // Check if date is valid
    if (isNaN(date.getTime())) return '-';

    const day = date.getDate().toString().padStart(2, '0');
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const year = date.getFullYear();

    return `${day}-${month}-${year}`;
  } catch (error) {
    return '-';
  }
};

/**
 * Formats time in seconds to a human-readable string (e.g., "1h 30m").
 * @param {number} seconds - The time in seconds.
 * @returns {string} Formatted time string.
 */
export const formatTimeSpent = (seconds) => {
  if (typeof seconds !== 'number' || isNaN(seconds) || seconds < 0) {
    return '0m';
  }

  const hours = Math.floor(seconds / 3600);
  const minutes = Math.round((seconds % 3600) / 60);

  if (hours > 0 && minutes > 0) {
    return `${hours}h ${minutes}m`;
  } else if (hours > 0) {
    return `${hours}h`;
  } else if (minutes > 0) {
    return `${minutes}m`;
  }
  return '0m';
};