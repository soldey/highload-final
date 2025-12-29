import random
import time
import requests

from locust import HttpUser, task, events, constant_throughput

BASE_URL = "http://localhost:8085"
DEVICE_IDS = [f"device_{i:03d}" for i in range(1, 21)]


def generate_metric():
    device_id = random.choice(DEVICE_IDS)
    is_anomaly = random.random() < 0.05

    if is_anomaly:
        cpu = random.uniform(85, 99)
    else:
        cpu = random.uniform(20, 70)

    return {
        "timestamp": int(time.time()),
        "device_id": device_id,
        "cpu": cpu,
        "rps": random.uniform(100, 500),
        "memory": random.uniform(40, 80),
    }


class HighloadUser(HttpUser):
    host = BASE_URL
    wait_time = constant_throughput(500)

    def on_start(self):
        with self.client.get("/health", name="health_check", catch_response=True) as response:
            if response.status_code != 200:
                response.failure(f"Service health check failed: {response.status_code}")

    @task
    def send_metric(self):
        metric = generate_metric()
        with self.client.post("/api/metrics",
                              json=metric,
                              name="post_metrics",
                              catch_response=True) as response:
            if response.status_code not in (200, 202):
                response.failure(f"Unexpected status code: {response.status_code}")


@events.test_stop.add_listener
def on_test_stop(environment, **kwargs):
    pass
