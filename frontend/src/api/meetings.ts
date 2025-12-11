const API_BASE = '/api';

export interface Meeting {
  id: string;
  title: string;
  status?: string;
  created_at?: string;
}

export interface ParticipantToken {
  token: string;
  authToken?: string;
  meeting_id: string;
}

export async function createMeeting(title: string): Promise<Meeting> {
  const response = await fetch(`${API_BASE}/meetings`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ title }),
  });

  if (!response.ok) {
    throw new Error('Failed to create meeting');
  }

  return response.json();
}

export async function getMeeting(id: string): Promise<Meeting> {
  const response = await fetch(`${API_BASE}/meetings/${id}`);

  if (!response.ok) {
    throw new Error('Failed to get meeting');
  }

  return response.json();
}

export async function listMeetings(): Promise<Meeting[]> {
  const response = await fetch(`${API_BASE}/meetings`);

  if (!response.ok) {
    throw new Error('Failed to list meetings');
  }

  return response.json();
}

export async function joinMeeting(
  meetingId: string,
  participantName: string
): Promise<ParticipantToken> {
  const response = await fetch(`${API_BASE}/meetings/${meetingId}/join`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ participant_name: participantName }),
  });

  if (!response.ok) {
    throw new Error('Failed to join meeting');
  }

  return response.json();
}
