FROM redmine:6.1.0

ENV RAILS_ENV=production

RUN mkdir -p config db files \
 && echo "production:\n  adapter: sqlite3\n  database: db/redmine.sqlite3\n  pool: 5\n  timeout: 5000" \
    > config/database.yml

VOLUME ["/usr/src/redmine/db", "/usr/src/redmine/files"]

EXPOSE 3000
