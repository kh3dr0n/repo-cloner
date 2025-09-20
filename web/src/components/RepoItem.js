import React, { useState } from 'react';

const RepoItem = ({ repository, onRemove, onTriggerBackup, onDownload }) => {
  const [actionLoading, setActionLoading] = useState('');

  const formatDate = (dateString) => {
    if (!dateString || dateString === '0001-01-01T00:00:00Z') {
      return 'Never';
    }
    return new Date(dateString).toLocaleString();
  };

  const getStatusClass = (status) => {
    return `status-badge status-${status}`;
  };

  const handleRemove = async () => {
    if (!window.confirm('Are you sure you want to remove this repository?')) {
      return;
    }

    setActionLoading('remove');
    try {
      await onRemove(repository.id);
    } finally {
      setActionLoading('');
    }
  };

  const handleTriggerBackup = async () => {
    setActionLoading('backup');
    try {
      await onTriggerBackup(repository.id);
    } finally {
      setActionLoading('');
    }
  };

  const handleDownload = async (format) => {
    setActionLoading(`download-${format}`);
    try {
      await onDownload(repository.id, format);
      // Keep loading state for a moment to show feedback
      setTimeout(() => setActionLoading(''), 1000);
    } catch (error) {
      setActionLoading('');
    }
  };

  const canDownload = repository.status === 'ready';
  const canBackup = ['ready', 'error'].includes(repository.status);

  return (
    <div className="repo-item">
      <div className="repo-header">
        <div className="repo-info">
          <div className="repo-name">{repository.name}</div>
          <div className="repo-url">{repository.url}</div>
          {repository.description && (
            <div className="repo-description">{repository.description}</div>
          )}
        </div>
        <div className="repo-actions">
          {canDownload && (
            <>
              <button
                className="btn btn-success"
                onClick={() => handleDownload('zip')}
                disabled={actionLoading === 'download-zip'}
              >
                {actionLoading === 'download-zip' ? (
                  <>
                    <div className="spinner"></div>
                    Downloading...
                  </>
                ) : (
                  'ZIP'
                )}
              </button>
              <button
                className="btn btn-success"
                onClick={() => handleDownload('tar')}
                disabled={actionLoading === 'download-tar'}
              >
                {actionLoading === 'download-tar' ? (
                  <>
                    <div className="spinner"></div>
                    Downloading...
                  </>
                ) : (
                  'TAR'
                )}
              </button>
            </>
          )}
          {canBackup && (
            <button
              className="btn btn-secondary"
              onClick={handleTriggerBackup}
              disabled={actionLoading === 'backup'}
            >
              {actionLoading === 'backup' ? (
                <>
                  <div className="spinner"></div>
                  Backing up...
                </>
              ) : (
                'Backup'
              )}
            </button>
          )}
          <button
            className="btn btn-danger"
            onClick={handleRemove}
            disabled={actionLoading === 'remove'}
          >
            {actionLoading === 'remove' ? (
              <>
                <div className="spinner"></div>
                Removing...
              </>
            ) : (
              'Remove'
            )}
          </button>
        </div>
      </div>
      <div className="repo-meta">
        <span className={getStatusClass(repository.status)}>
          {repository.status}
        </span>
        <span className="last-backup">
          Last backup: {formatDate(repository.last_backup)}
        </span>
      </div>
    </div>
  );
};

export default RepoItem;