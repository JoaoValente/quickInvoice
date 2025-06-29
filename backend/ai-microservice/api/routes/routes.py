from flask import Blueprint, request, jsonify
import sys
import os

# Add services path
sys.path.append('/app/api/services')
from OCRService import OCRService

ocr_blueprint = Blueprint('ocr', __name__)
ocr_service = OCRService()

@ocr_blueprint.route('/ocr', methods=['POST'])
def process_ocr():
    """
    Process uploaded file for OCR text extraction and QR code detection
    """
    try:
        if 'file' not in request.files:
            return jsonify({'error': 'No file provided'}), 400
        
        file = request.files['file']
        if file.filename == '':
            return jsonify({'error': 'No file selected'}), 400
        
        # Read file data
        file_data = file.read()
        
        # Process with OCR service
        ocr_text, qr_codes = ocr_service.process_heic(file_data)
        
        return jsonify({
            'success': True,
            'ocr_text': ocr_text,
            'qr_codes': qr_codes
        }), 200
        
    except Exception as e:
        return jsonify({
            'success': False,
            'error': str(e)
        }), 500

@ocr_blueprint.route('/health', methods=['GET'])
def health_check():
    """
    Health check endpoint
    """
    return jsonify({'status': 'healthy', 'service': 'ai-microservice'}), 200
