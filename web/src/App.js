import React, { useState, useEffect } from 'react';
import AddRepoForm from './components/AddRepoForm';
import RepoList from './components/RepoList';
import { repoService } from './services/api';

function App() {
  const [repositories, setRepositories] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    loadRepositories();
    // Auto-refresh every 30 seconds
    const interval = setInterval(loadRepositories, 30000);
    return () => clearInterval(interval);
  }, []);

  const loadRepositories = async () => {
    try {
      setLoading(true);
      const repos = await repoService.getRepositories();
      setRepositories(repos);
      setError('');
    } catch (err) {
      setError('Failed to load repositories: ' + (err.response?.data?.error || err.message));
    } finally {
      setLoading(false);
    }
  };

  const handleAddRepository = async (repoData) => {
    try {
      setLoading(true);
      setError('');
      await repoService.addRepository(repoData);
      setSuccess('Repository added successfully! It will be cloned in the background.');
      setTimeout(() => setSuccess(''), 5000);
      await loadRepositories();
    } catch (err) {
      setError('Failed to add repository: ' + (err.response?.data?.error || err.message));
    } finally {
      setLoading(false);
    }
  };

  const handleRemoveRepository = async (id) => {
    try {
      setError('');
      await repoService.removeRepository(id);
      setSuccess('Repository removed successfully!');
      setTimeout(() => setSuccess(''), 3000);
      await loadRepositories();
    } catch (err) {
      setError('Failed to remove repository: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleTriggerBackup = async (id) => {
    try {
      setError('');
      await repoService.triggerBackup(id);
      setSuccess('Backup triggered successfully!');
      setTimeout(() => setSuccess(''), 3000);
      await loadRepositories();
    } catch (err) {
      setError('Failed to trigger backup: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleDownload = async (id, format) => {
    try {
      setError('');
      await repoService.downloadRepository(id, format);
    } catch (err) {
      setError('Failed to download repository: ' + (err.response?.data?.error || err.message));
    }
  };

  const dismissError = () => setError('');
  const dismissSuccess = () => setSuccess('');

  return (
    <div className="container">
      <div className="header">
        <h1>Git Repository Backup Service</h1>
        <p>Backup and manage your favorite public Git repositories</p>
      </div>

      {error && (
        <div className="error">
          {error}
          <button
            onClick={dismissError}
            style={{ float: 'right', background: 'none', border: 'none', color: 'inherit', cursor: 'pointer' }}
          >
            ×
          </button>
        </div>
      )}

      {success && (
        <div className="success">
          {success}
          <button
            onClick={dismissSuccess}
            style={{ float: 'right', background: 'none', border: 'none', color: 'inherit', cursor: 'pointer' }}
          >
            ×
          </button>
        </div>
      )}

      <AddRepoForm onAddRepository={handleAddRepository} loading={loading} />

      <RepoList
        repositories={repositories}
        onRemoveRepository={handleRemoveRepository}
        onTriggerBackup={handleTriggerBackup}
        onDownload={handleDownload}
        loading={loading && repositories.length === 0}
      />
    </div>
  );
}

export default App;