from flask import Blueprint, request, jsonify
from services.OCRService import OCRService

ocr_blueprint = Blueprint('ocr', __name__)
ocr_service = OCRService()

@ocr_blueprint.route('/ocr', methods=['POST'])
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