from flask import Flask, render_template, jsonify
import psutil
import time
import platform

app = Flask(__name__)

class SystemInfo:
    def get_all(self):
        cpu = psutil.cpu_percent(interval=0.1)
        memory = psutil.virtual_memory()
        disk = psutil.disk_usage('/')

        gpu = {'available': False}
        try:
            import pynvml
            pynvml.nvmlInit()
            h = pynvml.nvmlDeviceGetHandleByIndex(0)
            info = pynvml.nvmlDeviceGetMemoryInfo(h)
            util = pynvml.nvmlDeviceGetUtilizationRates(h)
            temp = pynvml.nvmlDeviceGetTemperature(h, pynvml.NVML_TEMPERATURE_GPU)
            pynvml.nvmlShutdown()
            gpu = {
                'available': True,
                'percent': util.gpu,
                'used': info.used,
                'total': info.total,
                'temperature': temp
            }
        except Exception:
            pass

        return {
            'cpu': {'percent': cpu, 'cores': psutil.cpu_count()},
            'memory': {'percent': memory.percent, 'used': memory.used, 'total': memory.total},
            'gpu': gpu,
            'disk': {'percent': disk.percent, 'used': disk.used, 'total': disk.total},
            'timestamp': time.time()
        }

sys_info = SystemInfo()

@app.route('/')
def index():
    return render_template('index.html')

@app.route('/data')
def data():
    return jsonify(sys_info.get_all())

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=False)