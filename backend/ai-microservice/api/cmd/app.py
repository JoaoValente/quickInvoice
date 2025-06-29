import sys
import os

# Add the parent directory to Python path so it can find the 'api' module
sys.path.insert(0, '/app')
sys.path.insert(0, '/app/api')

from flask import Flask

# Import the routes directly
sys.path.append('/app/api/routes')
from routes import ocr_blueprint

app = Flask(__name__)
app.register_blueprint(ocr_blueprint)

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=True)