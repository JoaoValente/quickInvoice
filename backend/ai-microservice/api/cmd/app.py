from flask import Flask, request, jsonify
from service import OCRService

app = Flask(__name__)
ocr_service = OCRService()

@app.route('/ocr', methods=['POST'])
def ocr():
    if 'file' not in request.files:
        return jsonify({'error': 'No file provided'}), 400
    file = request.files['file']
    try:
        ocr_text, qr_codes = ocr_service.process_heic(file.read())
        return jsonify({
            'ocr_text': ocr_text,
            'qr_codes': qr_codes
        })
    except Exception as e:
        return jsonify({'error': str(e)}), 400

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)