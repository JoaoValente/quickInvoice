from flask import Flask, request, jsonify
from PIL import Image
import io
import pyheif
import pytesseract
import cv2
import numpy as np
from pyzbar.pyzbar import decode

app = Flask(__name__)

@app.route('/ocr', methods=['POST'])
def ocr():
    if 'file' not in request.files:
        return jsonify({'error': 'No file provided'}), 400
    file = request.files['file']
    heif_file = pyheif.read_heif(file.read())
    image = Image.frombytes(
        heif_file.mode, 
        heif_file.size, 
        heif_file.data,
        "raw",
        heif_file.mode,
        heif_file.stride,
    )
    # OCR
    text = pytesseract.image_to_string(image)

    # QR code detection
    # Convert PIL image to OpenCV format
    cv_img = cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)
    qr_codes = decode(cv_img)
    qr_results = []
    for qr in qr_codes:
        qr_results.append(qr.data.decode('utf-8'))

    return jsonify({
        'ocr_text': text,
        'qr_codes': qr_results
    })

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)