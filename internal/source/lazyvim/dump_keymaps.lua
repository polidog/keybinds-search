-- Dump all keymaps with descriptions as JSON to stdout.
-- Run via: nvim --headless -c "luafile dump_keymaps.lua" -c "qa!"
local out = {}
local modes = { 'n', 'v', 'x', 'i', 't', 'o', 'c', 's' }
for _, mode in ipairs(modes) do
  for _, m in ipairs(vim.api.nvim_get_keymap(mode)) do
    if m.desc and m.desc ~= '' then
      table.insert(out, {
        mode = mode,
        lhs = m.lhs:gsub(' ', '<Space>'),
        desc = m.desc,
        rhs = m.rhs or '',
      })
    end
  end
end
io.write(vim.json.encode(out))
