import React from 'react';
import RepoItem from './RepoItem';

const RepoList = ({ repositories, onRemoveRepository, onTriggerBackup, onDownload, loading }) => {
  if (loading) {
    return (
      <div className="repos-list">
        <div className="loading">Loading repositories...</div>
      </div>
    );
  }

  if (!repositories || repositories.length === 0) {
    return (
      <div className="repos-list">
        <h2>Repositories</h2>
        <div className="empty-state">
          <p>No repositories added yet.</p>
          <p>Add a repository above to get started.</p>
        </div>
      </div>
    );
  }

  return (
    <div className="repos-list">
      <h2>Repositories ({repositories.length})</h2>
      {repositories.map((repo) => (
        <RepoItem
          key={repo.id}
          repository={repo}
          onRemove={onRemoveRepository}
          onTriggerBackup={onTriggerBackup}
          onDownload={onDownload}
        />
      ))}
    </div>
  );
};

export default RepoList;