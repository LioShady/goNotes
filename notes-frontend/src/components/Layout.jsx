import { Link, useNavigate } from 'react-router-dom';
import { api, getTokens, setTokens } from '../api';

export default function Layout({ children }) {
    const navigate = useNavigate();

    async function handleLogout() {
        const tokens = getTokens();
        try {
            if (tokens?.refresh_token) await api.logout(tokens.refresh_token);
        } catch { /* ignore */ }
        setTokens(null);
        navigate('/');
    }

    return (
        <div className="app">
            <header className="header">
                <Link to="/notes" className="logo">📝 Заметки</Link>
                <button className="btn btn-ghost" onClick={handleLogout}>Выйти</button>
            </header>
            <main className="main">{children}</main>
        </div>
    );
}