import pyheif
from PIL import Image
import pytesseract
import cv2
import numpy as np
from pyzbar.pyzbar import decode
import io

class OCRService:
    def process_heic(self, file_bytes):
        try:
            heif_file = pyheif.read_heif(file_bytes)
            image = Image.frombytes(
                heif_file.mode,
                heif_file.size,
                heif_file.data,
                "raw",
                heif_file.mode,
                heif_file.stride,
            )
        except Exception as e:
            raise Exception(f'Failed to process HEIC image: {str(e)}')

        # OCR
        text = pytesseract.image_to_string(image)

        # QR code detection
        cv_img = cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)
        qr_codes = decode(cv_img)
        qr_results = [qr.data.decode('utf-8') for qr in qr_codes]

        return text, qr_results