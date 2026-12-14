FROM python:3.12-slim
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg libgomp1 ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt && mkdir /models && chown 65532:65532 /models
COPY worker.py alignment.py ./
USER 65532:65532
ENV HF_HOME=/models PYTHONDONTWRITEBYTECODE=1
CMD ["python", "-u", "worker.py"]
