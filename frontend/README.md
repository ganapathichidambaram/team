# JIRA Dashboard Frontend

A simplified, clean dashboard for viewing JIRA features and team backlog information.

## Features

- **Features Tab**: Displays all JIRA features/issues with pagination
- **Team Backlog Tab**: Shows team member information and their backlog items
- **Clean UI**: Built with Tailwind CSS for a modern, responsive design
- **Pagination**: Efficient data loading with configurable page sizes
- **Real-time Data**: Connects to your JIRA backend API

## API Endpoints

The dashboard connects to these backend endpoints:

- `GET /api/v1/jira/features` - Fetch JIRA features/issues
- `GET /api/v1/jira/users/backlogs` - Fetch team backlog information

## Getting Started

1. **Install dependencies:**
   ```bash
   npm install
   ```

2. **Start the development server:**
   ```bash
   npm start
   ```

3. **Build for production:**
   ```bash
   npm run build
   ```

## Configuration

The frontend is configured to proxy requests to `http://localhost:8080` (your backend server). Make sure your backend is running on this port.

## Dependencies

- React 18
- Axios for API calls
- Tailwind CSS for styling

## Project Structure

```
src/
├── App.js              # Main application component
├── index.js            # Application entry point
├── index.css           # Global styles (Tailwind CSS)
└── components/
    ├── FeaturesTab.js  # Features/issues display component
    └── TeamBacklogTab.js # Team backlog display component
```

## Usage

1. **Features Tab**: View all JIRA features with status, priority, assignee, and creation date
2. **Team Backlog Tab**: Monitor team member workloads and activity levels
3. **Pagination**: Navigate through large datasets efficiently
4. **Responsive Design**: Works on desktop and mobile devices

## Backend Requirements

Ensure your backend provides the expected data structure:

- Features endpoint should return `{ issues: [...], total: number }`
- Team backlog endpoint should return `{ users: [...], total: number }`

Each issue should have: `key`, `summary`, `status`, `priority`, `issueType`, `assignee`, `created`
Each user should have: `user` object with `username`, `displayName`, `email`, `team`, `role`, `active`
