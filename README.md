# URL Shortener

This app shortens URLs into random 6 character codes. Includes signup and login functionality, with passwords hashed with bcrypt.

Live: https://url-shortener-obx0.onrender.com/health (free hosting, so the first load can take a minute)

## Features

- Users can create an account, and shorten a URL into a random 6 character code
- When anyone enters a shortcode, they will be redirected to the original URL
- The owner of a shortcode can get the click (visit) count back, and any user who is not the owner and tries to request the stats of their shortcode will get a 404
- Bcrypt hashing protects users' passwords and makes them expensive to guess
- Rate limiting prevents users from requesting more than 10 login attempts per minute per IP

## Built with

- Go/SQL
- Data lives locally on SQLite, and live on Turso
- Packaged in Docker, and runs on Render
- Tests run on GitHub Actions on every push and pull request to main on Ubuntu
- Used Prometheus and Grafana locally to collect and graph metrics

## Run it locally

With Go installed, in the project folder:

```
go run .
```

Then open http://localhost:8000/health

## Observability

The app writes down the method, status, duration, and path for every request sent. /metrics shows a count for each status code as they stand when you ask, and the counts go back to zero when the app restarts

### Run Prometheus and Grafana

With Docker Desktop running and the app started, open PowerShell in the url-shortener folder and run:

```powershell
docker run -d --name prometheus -p 9090:9090 -v "${PWD}\observability\prometheus.yml:/etc/prometheus/prometheus.yml" prom/prometheus
docker run -d --name grafana -p 3000:3000 grafana/grafana
```

### Steps to run Grafana

1. Open Grafana on http://localhost:3000, and log in with the username **admin** and the password **admin**, and press skip when it asks you to set a new password
2. Go to **Data sources** under **Connections**, and press **Add data source** and then **prometheus**, and put the address **http://host.docker.internal:9090** inside the **Prometheus server URL** box, and then press **Save & test**
3. Go to **Dashboards** and press **New**, and then **Import dashboard**, press **Upload dashboard JSON file**, and navigate to **observability\dashboard.json**
4. If the panel says **No data**, hover over the panel, and press **Edit**, then press **Run queries** 

The setup watches the copy running on your computer. It does not watch the live Render copy.
