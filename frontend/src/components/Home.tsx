import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { createMeeting } from '../api/meetings';

function Home() {
  const navigate = useNavigate();
  const [title, setTitle] = useState('');
  const [joinId, setJoinId] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleCreate = async () => {
    setLoading(true);
    setError(null);
    try {
      const meeting = await createMeeting(title || 'New Meeting');
      navigate(`/room/${meeting.id}`);
    } catch (err) {
      setError('Failed to create meeting. Please try again.');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleJoin = () => {
    if (joinId.trim()) {
      navigate(`/room/${joinId.trim()}`);
    }
  };

  return (
    <div className="container">
      <h1>Cloudflare RealtimeKit PoC</h1>

      <div className="card">
        <h2 style={{ marginBottom: '1rem' }}>Create a Meeting</h2>
        <input
          type="text"
          placeholder="Meeting title (optional)"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <button className="btn" onClick={handleCreate} disabled={loading}>
          {loading ? 'Creating...' : 'Create Meeting'}
        </button>
      </div>

      <div className="card">
        <h2 style={{ marginBottom: '1rem' }}>Join a Meeting</h2>
        <input
          type="text"
          placeholder="Enter meeting ID"
          value={joinId}
          onChange={(e) => setJoinId(e.target.value)}
        />
        <button
          className="btn btn-secondary"
          onClick={handleJoin}
          disabled={!joinId.trim()}
        >
          Join Meeting
        </button>
      </div>

      {error && <p className="error">{error}</p>}
    </div>
  );
}

export default Home;
