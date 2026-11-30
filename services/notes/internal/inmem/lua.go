package inmem

// invalidateScript атомарно удаляет ключ заметки и снимает его id
// из всех индексов по тегам, в которых он мог оказаться.
//
// KEYS[1]  — ключ заметки (note:{id})
// ARGV[1]  — префикс индекса по тегу (note:tag:)
// ARGV[2]  — id заметки (строка)
// ARGV[3..] — список тегов заметки
const invalidateScript = `
local note_key = KEYS[1]
local tag_prefix = ARGV[1]
local note_id = ARGV[2]

for i = 3, #ARGV do
	local tag_key = tag_prefix .. ARGV[i]
	redis.call("SREM", tag_key, note_id)
end

redis.call("DEL", note_key)

return 1
`

// invalidateAllTagsScript снимает id заметки со всех индексов по тегам,
// перечисленных в ARGV, не трогая сам ключ заметки.
// Используется, когда теги заметки меняются (старые теги нужно снять).
//
// ARGV[1] — префикс индекса по тегу (note:tag:)
// ARGV[2] — id заметки (строка)
// ARGV[3..] — список тегов
const invalidateAllTagsScript = `
local tag_prefix = ARGV[1]
local note_id = ARGV[2]

for i = 3, #ARGV do
	local tag_key = tag_prefix .. ARGV[i]
	redis.call("SREM", tag_key, note_id)
end

return 1
`
