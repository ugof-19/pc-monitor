import psutil
import platform


class SystemInfo:
    def __init__(self):
        self.platform = platform.system()

    def get_cpu_usage(self):
        return psutil.cpu_percent(interval=0.1)

    def get_cpu_info(self):
        return {
            'percent': psutil.cpu_percent(interval=0.1),
            'cores': psutil.cpu_count(),
            'freq': psutil.cpu_freq().current if psutil.cpu_freq() else 0
        }

    def get_memory_info(self):
        mem = psutil.virtual_memory()
        return {
            'percent': mem.percent,
            'used': mem.used,
            'total': mem.total
        }

    def get_disk_info(self):
        disk = psutil.disk_usage('/')
        return {
            'percent': disk.percent,
            'used': disk.used,
            'total': disk.total
        }

    def get_gpu_info(self):
        try:
            import pynvml
            pynvml.nvmlInit()
            handle = pynvml.nvmlDeviceGetHandleByIndex(0)
            info = pynvml.nvmlDeviceGetMemoryInfo(handle)
            util = pynvml.nvmlDeviceGetUtilizationRates(handle)
            temp = pynvml.nvmlDeviceGetTemperature(handle, pynvml.NVML_TEMPERATURE_GPU)
            pynvml.nvmlShutdown()
            return {
                'available': True,
                'percent': util.gpu,
                'memory_used': info.used,
                'memory_total': info.total,
                'temperature': temp
            }
        except Exception:
            return {
                'available': False,
                'percent': 0,
                'memory_used': 0,
                'memory_total': 0,
                'temperature': 0
            }