# Development schema reset

`0001_reset_public_schema.sql` drops and recreates the empty `public` schema. It permanently deletes every object and all data in `public`, including objects unrelated to this app. Stop the API before running it, and use it only against a development database. Ent recreates the application tables when the API starts with `APP_ENV=development`.

From the repository root, run:

```powershell
psql -h localhost -p 5432 -U postgres -d jnt_ops -v ON_ERROR_STOP=1 -f migrations/dev/0001_reset_public_schema.sql
```

Replace the host, port, username, and database with the values from your `.env` file. This project does not yet have a versioned migration runner; Ent's development startup calls `Schema.Create` to build the tables from the generated Ent schema.
