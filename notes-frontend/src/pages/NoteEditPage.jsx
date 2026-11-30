import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api';

export default function NoteEditPage() {
    const { id } = useParams();
    const navigate = useNavigate();

    const [note, setNote] = useState(null);
    const [title, setTitle] = useState('');
    const [body, setBody] = useState('');
    const [tagsInput, setTagsInput] = useState('');
    const [loading, setLoading] = useState(true);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');

    useEffect(() => {
        (async () => {
            try {
                const data = await api.getNote(id);
                setNote(data);
                setTitle(data.title || '');
                setBody(data.body || '');
                setTagsInput((data.tags || []).map((t) => t.name).join(', '));
            } catch (err) {
                setError(err.status === 404 ? 'Заметка не найдена' : err.message);
            } finally {
                setLoading(false);
            }
        })();
    }, [id]);

    function parseTags(str) {
        return str
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
    }

    async function save() {
        setError('');
        setSaving(true);
        try {
            await api.updateNote(id, { title, body });
            const tags = parseTags(tagsInput);
            await api.setNoteTags(id, tags);
            navigate('/notes');
        } catch (err) {
            setError(err.message);
        } finally {
            setSaving(false);
        }
    }

    async function remove() {
        if (!window.confirm('Удалить эту заметку?')) return;
        try {
            await api.deleteNote(id);
            navigate('/notes');
        } catch (err) {
            setError(err.message);
        }
    }

    if (loading) return <div className="muted">Загрузка...</div>;
    if (error && !note) return <div className="error">{error}</div>;
    if (!note) return null;

    return (
        <div className="note-edit">
            <input
                className="input-title"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Заголовок"
            />

            <textarea
                className="input-body"
                value={body}
                onChange={(e) => setBody(e.target.value)}
                placeholder="Текст заметки..."
                rows={14}
            />

            <label className="field">
                Теги (через запятую)
                <input
                    value={tagsInput}
                    onChange={(e) => setTagsInput(e.target.value)}
                    placeholder="работа, важное, срочно"
                />
            </label>

            {error && <div className="error">{error}</div>}

            <div className="actions">
                <button className="btn btn-primary" onClick={save} disabled={saving}>
                    {saving ? 'Сохранение...' : 'Сохранить'}
                </button>
                <button className="btn" onClick={() => navigate('/notes')}>Отмена</button>
                <button className="btn btn-danger" onClick={remove}>Удалить</button>
            </div>
        </div>
    );
}