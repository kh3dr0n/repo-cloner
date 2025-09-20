import React, { useState } from 'react';

const AddRepoForm = ({ onAddRepository, loading }) => {
  const [formData, setFormData] = useState({
    url: '',
    name: '',
    description: '',
  });

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!formData.url.trim()) return;

    onAddRepository({
      url: formData.url.trim(),
      name: formData.name.trim() || undefined,
      description: formData.description.trim() || undefined,
    });

    setFormData({
      url: '',
      name: '',
      description: '',
    });
  };

  return (
    <div className="add-repo-form">
      <h2>Add Repository</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="url">Repository URL *</label>
          <input
            type="url"
            id="url"
            name="url"
            value={formData.url}
            onChange={handleChange}
            placeholder="https://github.com/user/repo.git"
            required
            disabled={loading}
          />
        </div>

        <div className="form-group">
          <label htmlFor="name">Custom Name (optional)</label>
          <input
            type="text"
            id="name"
            name="name"
            value={formData.name}
            onChange={handleChange}
            placeholder="Custom repository name"
            disabled={loading}
          />
        </div>

        <div className="form-group">
          <label htmlFor="description">Description (optional)</label>
          <textarea
            id="description"
            name="description"
            value={formData.description}
            onChange={handleChange}
            placeholder="Repository description"
            disabled={loading}
          />
        </div>

        <button type="submit" className="btn btn-primary" disabled={loading || !formData.url.trim()}>
          {loading ? 'Adding...' : 'Add Repository'}
        </button>
      </form>
    </div>
  );
};

export default AddRepoForm;