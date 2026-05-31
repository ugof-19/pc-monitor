import psutil
import time
import socket
import struct
import subprocess

def get_windows_cpu():
    return psutil.cpu_percent(interval=0.1)

def get_windows_memory():
    mem = psutil.virtual_memory()
    return {
        'percent': mem.percent,
        'used': mem.used,
        'total': mem.total
    }

def get_windows_disk():
    disk = psutil.disk_usage('C:\\')
    return {
        'percent': disk.percent,
        'used': disk.used,
        'total': disk.total
    }

def get_windows_gpu():
    try:
        import subprocess
        result = subprocess.run(
            ['nvidia-smi', '--query-gpu=utilization.gpu,memory.used,memory.total,temperature.gpu',
             '--format=csv,noheader,nounits'],
            capture_output=True, text=True, timeout=5
        )
        if result.returncode == 0:
            parts = result.stdout.strip().split(',')
            return {
                'available': True,
                'percent': float(parts[0]),
                'memory_used': float(parts[1]) * 1024 * 1024,
                'memory_total': float(parts[2]) * 1024 * 1024,
                'temperature': float(parts[3])
            }
    except Exception:
        pass

    try:
        import wmi
        w = wmi.WMI()
        for gpu in w.Win32_VideoController():
            return {
                'available': True,
                'percent': 0,
                'memory_used': 0,
                'memory_total': int(gpu.AdapterRAM or 0),
                'temperature': 0
            }
    except Exception:
        pass

    return {'available': False, 'percent': 0, 'memory_used': 0, 'memory_total': 0, 'temperature': 0}

def get_all():
    return {
        'cpu': {'percent': get_windows_cpu(), 'cores': psutil.cpu_count()},
        'memory': get_windows_memory(),
        'gpu': get_windows_gpu(),
        'disk': get_windows_disk(),
        'timestamp': time.time()
    }