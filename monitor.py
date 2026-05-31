#!/usr/bin/env python3
import tkinter as tk
from system_info import SystemInfo
from gui import MonitorGUI
import threading
import time


class Monitor:
    def __init__(self):
        self.root = tk.Tk()
        self.sys_info = SystemInfo()
        self.gui = MonitorGUI(self.root)

        self.running = True
        self.thread = threading.Thread(target=self._poll, daemon=True)
        self.thread.start()

        self.root.protocol("WM_DELETE_WINDOW", self._on_close)
        self.root.mainloop()

    def _poll(self):
        while self.running:
            cpu = self.sys_info.get_cpu_info()
            memory = self.sys_info.get_memory_info()
            gpu = self.sys_info.get_gpu_info()
            disk = self.sys_info.get_disk_info()

            self.root.after(0, lambda: self.gui.update(cpu, memory, gpu, disk))
            time.sleep(1)

    def _on_close(self):
        self.running = False
        self.root.destroy()


if __name__ == '__main__':
    Monitor()