FROM python:3.11-slim

WORKDIR /app

# Install system dependencies for image processing and OpenCV
RUN apt-get update && \
    apt-get install -y \
    libglib2.0-0 \
    libsm6 \
    libxrender1 \
    libxext6 \
    tesseract-ocr \
    libopenjp2-7 \
    libtiff-dev \
    libgl1-mesa-glx \
    libglib2.0-0 \
    libgtk-3-0 \
    libavcodec-dev \
    libavformat-dev \
    libswscale-dev \
    libv4l-dev \
    libxvidcore-dev \
    libx264-dev \
    libjpeg-dev \
    libpng-dev \
    libtiff-dev \
    libatlas-base-dev \
    gfortran \
    libzbar0 \
    libzbar-dev \
    && rm -rf /var/lib/apt/lists/*

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

# Set Python path to include /app so imports work
ENV PYTHONPATH="/app:${PYTHONPATH}"

EXPOSE 5000

CMD ["python", "api/cmd/app.py"]