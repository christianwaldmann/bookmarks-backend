


## Useful commands

- start app: gunicorn api.wsgi:application --bind 0.0.0.0:3000
- create admin user: python manage.py createsuperuser
- login and get token: curl http://localhost:3000/v1/auth/login --data-raw '{"username": "admin", "password": "admin"}' -H 'Content-Type: application/json'
- get bookmarks: curl -H 'Authorization: Token <token>' http://localhost:3000/v1/bookmarks -i
- create bookmark: curl -H 'Authorization: Token <token>' http://localhost:3000/v1/bookmarks --data-raw '{"text": "1", "url": "2", "category": "3"}' -H 'Content-Type: application/json'
