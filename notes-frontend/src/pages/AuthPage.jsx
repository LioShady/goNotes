import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api, setTokens } from '../api';

export default function AuthPage() {
    const navigate = useNavigate();
    const [mode, setMode] = useState('login'); // 'login' | 'register'
    const [form, setForm] = useState({ login: '', name: '', password: '' });
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);

    function onChange(e) {
        setForm({ ...form, [e.target.name]: e.target.value });
    }

    async function onSubmit(e) {
        e.preventDefault();
        setError('');
        setLoading(true);
        try {
            const payload =
                mode === 'register'
                    ? { login: form.login, name: form.name, password: form.password }
                    : { login: form.login, password: form.password };

            const tokens = mode === 'register' ? await api.register(payload) : await api.login(payload);
            setTokens(tokens);
            navigate('/notes');
        } catch (err) {
            if (err.status === 409) setError('Этот логин уже занят');
            else if (err.status === 401) setError('Неверный логин или пароль');
            else setError(err.message || 'Ошибка');
        } finally {
            setLoading(false);
        }
    }

    return (
        <div className="auth-wrap">
            <form className="card auth-card" onSubmit={onSubmit}>
                <h1>{mode === 'login' ? 'Вход' : 'Регистрация'}</h1>

                <label>Логин
                    <input name="login" value={form.login} onChange={onChange} required autoComplete="username" />
                </label>

                {mode === 'register' && (
                    <label>Имя
                        <input name="name" value={form.name} onChange={onChange} required />
                    </label>
                )}

                <label>Пароль
                    <input
                        name="password" type="password" value={form.password}
                        onChange={onChange} required minLength={6} autoComplete="current-password"
                    />
                </label>

                {error && <div className="error">{error}</div>}

                <button className="btn btn-primary" disabled={loading}>
                    {loading ? '...' : mode === 'login' ? 'Войти' : 'Зарегистрироваться'}
                </button>

                <div className="switch">
                    {mode === 'login' ? (
                        <>Нет аккаунта? <a onClick={() => { setMode('register'); setError(''); }}>Регистрация</a></>
                    ) : (
                        <>Уже есть аккаунт? <a onClick={() => { setMode('login'); setError(''); }}>Вход</a></>
                    )}
                </div>
            </form>
        </div>
    );
}