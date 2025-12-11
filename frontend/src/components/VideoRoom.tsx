import { useState, useEffect, useCallback, useMemo } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  RealtimeKitProvider,
  useRealtimeKitClient,
} from '@cloudflare/realtimekit-react';
import {
  RtkMeeting,
  createDefaultConfig,
} from '@cloudflare/realtimekit-react-ui';
import { joinMeeting, getMeeting, type Meeting } from '../api/meetings';

// Join form component
function JoinForm({
  meetingInfo,
  meetingId,
  onJoin,
  loading,
  error,
}: {
  meetingInfo: Meeting | null;
  meetingId: string;
  onJoin: (name: string) => void;
  loading: boolean;
  error: string | null;
}) {
  const navigate = useNavigate();
  const [participantName, setParticipantName] = useState('');

  const handleJoin = () => {
    if (!participantName.trim()) return;
    onJoin(participantName);
  };

  return (
    <div className="container">
      <h1>{meetingInfo?.title || 'Join Meeting'}</h1>
      {meetingId && (
        <p style={{ color: '#888', marginBottom: '1rem' }}>
          Meeting ID: {meetingId}
        </p>
      )}

      <div className="card">
        <h2 style={{ marginBottom: '1rem' }}>Enter your name</h2>
        <input
          type="text"
          placeholder="Your name"
          value={participantName}
          onChange={(e) => setParticipantName(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleJoin()}
        />
        <button
          className="btn"
          onClick={handleJoin}
          disabled={loading || !participantName.trim()}
        >
          {loading ? 'Joining...' : 'Join Meeting'}
        </button>
      </div>

      {error && <p className="error">{error}</p>}

      <button
        className="btn btn-secondary"
        style={{ marginTop: '1rem' }}
        onClick={() => navigate('/')}
      >
        Back to Home
      </button>
    </div>
  );
}

function VideoRoom() {
  const { meetingId } = useParams<{ meetingId: string }>();
  const navigate = useNavigate();

  const [meeting, initMeeting] = useRealtimeKitClient();
  const [meetingInfo, setMeetingInfo] = useState<Meeting | null>(null);
  const [joined, setJoined] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Create default UI config
  const config = useMemo(() => createDefaultConfig(), []);

  // Fetch meeting info on mount
  useEffect(() => {
    if (meetingId) {
      getMeeting(meetingId)
        .then(setMeetingInfo)
        .catch((err) => {
          console.error('Failed to get meeting:', err);
        });
    }
  }, [meetingId]);

  // Handle meeting end
  useEffect(() => {
    if (meeting) {
      const handleRoomLeft = () => {
        console.log('Left the room');
        setJoined(false);
        navigate('/');
      };

      meeting.self.on('roomLeft', handleRoomLeft);

      return () => {
        meeting.self.off('roomLeft', handleRoomLeft);
      };
    }
  }, [meeting, navigate]);

  const handleJoin = useCallback(
    async (participantName: string) => {
      if (!meetingId) return;

      setLoading(true);
      setError(null);

      try {
        // Get auth token from backend
        const result = await joinMeeting(meetingId, participantName);
        const authToken = result.token || result.authToken;

        if (!authToken) {
          throw new Error('No auth token received');
        }

        console.log('Initializing meeting with token...');

        // Initialize the RealtimeKit client
        await initMeeting({
          authToken,
          defaults: {
            audio: true,
            video: true,
          },
        });

        setJoined(true);
        console.log('Meeting joined successfully');
      } catch (err) {
        console.error('Failed to join meeting:', err);
        setError('Failed to join meeting. Please try again.');
      } finally {
        setLoading(false);
      }
    },
    [meetingId, initMeeting]
  );

  // Show join form if not joined yet
  if (!joined || !meeting) {
    return (
      <JoinForm
        meetingInfo={meetingInfo}
        meetingId={meetingId || ''}
        onJoin={handleJoin}
        loading={loading}
        error={error}
      />
    );
  }

  // Render the meeting UI with React components
  return (
    <div style={{ height: '100vh', width: '100vw' }}>
      <RealtimeKitProvider value={meeting}>
        <RtkMeeting
          meeting={meeting}
          config={config}
          showSetupScreen={false}
          style={{ height: '100%', width: '100%' }}
        />
      </RealtimeKitProvider>
    </div>
  );
}

export default VideoRoom;
