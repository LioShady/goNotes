import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import PrivateRoute from './components/PrivateRoute';
import Layout from './components/Layout';
import AuthPage from './pages/AuthPage';
import NotesListPage from './pages/NotesListPage';
import NoteEditPage from './pages/NoteEditPage';

export default function App() {
  return (
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<AuthPage />} />
          <Route
              path="/notes"
              element={
                <PrivateRoute>
                  <Layout><NotesListPage /></Layout>
                </PrivateRoute>
              }
          />
          <Route
              path="/notes/:id"
              element={
                <PrivateRoute>
                  <Layout><NoteEditPage /></Layout>
                </PrivateRoute>
              }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
  );
}