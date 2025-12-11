import { Routes, Route } from 'react-router-dom';
import Home from './components/Home';
import VideoRoom from './components/VideoRoom';

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/room/:meetingId" element={<VideoRoom />} />
    </Routes>
  );
}

export default App;
