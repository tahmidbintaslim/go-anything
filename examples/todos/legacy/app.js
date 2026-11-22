// Realistic legacy Node app: in-memory todos, gzip, cookies, redirects, binary.
const express = require('express'), compression = require('compression'), crypto = require('crypto');
const app = express();
app.use(compression({ threshold: 0 }));
app.use(express.json()); app.use(express.urlencoded({ extended: false }));
let todos = [{ id: 1, title: 'buy milk', done: false, created_at: new Date().toISOString() },
             { id: 2, title: 'ship go-anything', done: true, created_at: new Date().toISOString() }];
let next = 3;
app.get('/', (req, res) => res.send('<h1>Todos</h1>'));
app.get('/api/todos', (req, res) => {
  let list = todos;
  if (req.query.done !== undefined) list = list.filter(t => String(t.done) === req.query.done);
  res.json({ count: list.length, items: list, request_id: crypto.randomUUID() });
});
app.get('/api/todos/:id', (req, res) => {
  const t = todos.find(t => t.id === Number(req.params.id));
  t ? res.json(t) : res.status(404).json({ error: 'not found' });
});
app.post('/api/todos', (req, res) => {
  if (!req.body.title) return res.status(422).json({ error: 'title required' });
  const t = { id: next++, title: req.body.title, done: false, created_at: new Date().toISOString() };
  todos.push(t);
  res.status(201).location(`http://${req.headers.host}/api/todos/${t.id}`).json(t);
});
app.post('/login', (req, res) => {
  if (req.body.password !== 'hunter2') return res.status(401).json({ error: 'bad credentials' });
  res.cookie('sid', crypto.randomBytes(8).toString('hex'), { httpOnly: true });
  res.json({ user: req.body.user, access_token: crypto.randomBytes(16).toString('hex') });
});
app.get('/me', (req, res) => req.headers.authorization === 'Bearer test' ? res.json({ user: 'bob' }) : res.sendStatus(401));
app.get('/old-todos', (req, res) => res.redirect(301, '/api/todos'));
app.get('/logo.png', (req, res) => res.type('png').send(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0, 0xff, 0xfe])));
app.get('/stats', (req, res) => res.json({ big: 9007199254740993, ratio: 0.5 }));
app.listen(process.env.PORT || 8000, () => console.log('legacy up'));
