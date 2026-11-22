// Runs app.js on every CPU core (pm2-style), the fair way to deploy Node on multi-core.
const cluster = require('cluster'), os = require('os');
if (cluster.isPrimary) { for (let i = 0; i < os.availableParallelism(); i++) cluster.fork(); }
else require('./app.js');
