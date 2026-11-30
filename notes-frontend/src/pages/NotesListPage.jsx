import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api } from '../api';

const PAGE_SIZE = 10;

export default function NotesListPage() {
    const navigate = useNavigate();
    const [notes, setNotes] = useState([]);
    const [tags, setTags] = useState([]);
    const [activeTag, setActiveTag] = useState('');
    const [offset, setOffset] = useState(0);
    const [hasMore, setHasMore] = useState(false);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');

    async function loadNotes(nextOffset = offset, tag = activeTag) {
        setLoading(true);
        setError('');
        try {
            const data = await api.listNotes({
                tag: tag || undefined,
                limit: PAGE_SIZE,
                offset: nextOffset,
            });
            setNotes(data);
            setHasMore(data.length === PAGE_SIZE);
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }

    async function loadTags() {
        try {
            setTags(await api.listTags());
        } catch { /* ignore */ }
    }

    useEffect(() => {
        loadNotes(0, '');
        loadTags();
        // eslint-disable-next-line
    }, []);

    function selectTag(tag) {
        const next = tag === activeTag ? '' : tag;
        setActiveTag(next);
        setOffset(0);
        loadNotes(0, next);
    }

    function prevPage() {
        const next = Math.max(0, offset - PAGE_SIZE);
        setOffset(next);
        loadNotes(next);
    }

    function nextPage() {
        const next = offset + PAGE_SIZE;
        setOffset(next);
        loadNotes(next);
    }

    async function createNote() {
        try {
            const note = await api.createNote({ title: 'Новая заметка', body: '' });
            navigate(`/notes/${note.id}`);
        } catch (err) {
            setError(err.message);
        }
    }

    return (
        <div className="notes-page">
            <div className="toolbar">
                <button className="btn btn-primary" onClick={createNote}>+ Новая заметка</button>
                <div className="tags">
                    {tags.map((t) => (
                        <button
                            key={t.id}
                            className={`tag ${activeTag === t.name ? 'tag-active' : ''}`}
                            onClick={() => selectTag(t.name)}
                        >
                            #{t.name}
                        </button>
                    ))}
                </div>
            </div>

            {error && <div className="error">{error}</div>}

            {loading ? (
                <div className="muted">Загрузка...</div>
            ) : notes.length === 0 ? (
                <div className="muted">Заметок пока нет. Создайте первую!</div>
            ) : (
                <div className="notes-grid">
                    {notes.map((note) => (
                        <Link key={note.id} to={`/notes/${note.id}`} className="card note-card">
                            <div className="note-title">
                                {note.is_welcome && <span className="badge">👋</span>}
                                {note.title || '(без названия)'}
                            </div>
                            <div className="note-body">{note.body}</div>
                            {note.tags?.length > 0 && (
                                <div className="note-tags">
                                    {note.tags.map((t) => (
                                        <span key={t.id} className="tag tag-small">#{t.name}</span>
                                    ))}
                                </div>
                            )}
                        </Link>
                    ))}
                </div>
            )}

            <div className="pagination">
                <button className="btn" onClick={prevPage} disabled={offset === 0}>← Назад</button>
                <span className="muted">Страница {offset / PAGE_SIZE + 1}</span>
                <button className="btn" onClick={nextPage} disabled={!hasMore}>Вперёд →</button>
            </div>
        </div>
    );
}