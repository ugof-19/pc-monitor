import tkinter as tk
from tkinter import ttk
import matplotlib.pyplot as plt
from matplotlib.backends.backend_tkagg import FigureCanvasTkAgg
from matplotlib.figure import Figure
import numpy as np


class MonitorGUI:
    def __init__(self, root):
        self.root = root
        self.root.title("PC Monitor")
        self.root.configure(bg='#1e1e1e')
        self.root.geometry("900x700")

        self.data_history = {
            'cpu': [],
            'memory': [],
            'gpu': [],
            'disk': []
        }
        self.max_history = 60

        self._setup_ui()

    def _setup_ui(self):
        title = tk.Label(
            self.root,
            text="PC Performance Monitor",
            font=("Segoe UI", 20, "bold"),
            bg='#1e1e1e',
            fg='#ffffff'
        )
        title.pack(pady=15)

        container = tk.Frame(self.root, bg='#1e1e1e')
        container.pack(fill='both', expand=True, padx=20, pady=10)

        for i in range(2):
            container.columnconfigure(i, weight=1, uniform='col')
        for i in range(2):
            container.rowconfigure(i, weight=1, uniform='row')

        self.cpu_frame = self._create_module(container, "CPU", '#00d4ff')
        self.memory_frame = self._create_module(container, "Memory", '#00ff88')
        self.gpu_frame = self._create_module(container, "GPU", '#ff6b6b')
        self.disk_frame = self._create_module(container, "Disk", '#ffd93d')

        self.cpu_frame.grid(row=0, column=0, padx=10, pady=10, sticky='nsew')
        self.memory_frame.grid(row=0, column=1, padx=10, pady=10, sticky='nsew')
        self.gpu_frame.grid(row=1, column=0, padx=10, pady=10, sticky='nsew')
        self.disk_frame.grid(row=1, column=1, padx=10, pady=10, sticky='nsew')

    def _create_module(self, parent, title, color):
        frame = tk.Frame(parent, bg='#2d2d2d', relief='flat', bd=0)
        frame.configure(highlightbackground=color, highlightthickness=2)

        header = tk.Frame(frame, bg='#2d2d2d')
        header.pack(fill='x', padx=15, pady=(10, 0))

        tk.Label(
            header,
            text=f"● {title}",
            font=("Segoe UI", 14, "bold"),
            bg='#2d2d2d',
            fg=color
        ).pack(side='left')

        value_label = tk.Label(
            header,
            text="0%",
            font=("Segoe UI", 18, "bold"),
            bg='#2d2d2d',
            fg='#ffffff'
        )
        value_label.pack(side='right')

        self._create_progress_bar(frame, color)

        fig = Figure(figsize=(4, 1.5), facecolor='#2d2d2d')
        ax = fig.add_subplot(111)
        ax.set_facecolor('#2d2d2d')
        ax.spines['bottom'].set_color(color)
        ax.spines['left'].set_color(color)
        ax.spines['top'].set_visible(False)
        ax.spines['right'].set_visible(False)
        ax.tick_params(colors='#888888', labelsize=7)
        ax.set_ylim(0, 100)
        ax.set_yticks([0, 50, 100])
        line, = ax.plot([], [], color=color, linewidth=1.5)
        canvas = FigureCanvasTkAgg(fig, master=frame)
        canvas.get_tkWidget().pack(fill='both', expand=True, padx=15, pady=(5, 10))

        frame.value_label = value_label
        frame.line = line
        frame.ax = ax

        return frame

    def _create_progress_bar(self, parent, color):
        canvas = tk.Canvas(parent, width=300, height=20, bg='#2d2d2d', highlightthickness=0)
        canvas.pack(fill='x', padx=15, pady=5)
        canvas.create_rectangle(0, 0, 0, 20, fill=color, outline='')
        canvas.progress_rect = canvas.create_rectangle(0, 0, 0, 20, fill='#444444', outline='')

    def update(self, cpu, memory, gpu, disk):
        self._update_module(self.cpu_frame, cpu, ['cpu'])
        self._update_module(self.memory_frame, memory, ['memory'])
        self._update_module(self.gpu_frame, gpu if gpu['available'] else None, ['gpu'])
        self._update_module(self.disk_frame, disk, ['disk'])

    def _update_module(self, frame, value, key):
        if value is None:
            frame.value_label.config(text="N/A")
            return

        percent = value['percent']
        frame.value_label.config(text=f"{percent:.0f}%")

        for k in key:
            self.data_history[k].append(percent)
            if len(self.data_history[k]) > self.max_history:
                self.data_history[k].pop(0)

        x = np.arange(len(self.data_history[key[0]]))
        frame.ax.clear()
        frame.ax.set_facecolor('#2d2d2d')
        frame.ax.spines['bottom'].set_color('#444444')
        frame.ax.spines['left'].set_color('#444444')
        frame.ax.spines['top'].set_visible(False)
        frame.ax.spines['right'].set_visible(False)
        frame.ax.tick_params(colors='#666666', labelsize=6)
        frame.ax.set_ylim(0, 100)
        frame.ax.set_yticks([0, 50, 100])
        frame.ax.plot(x, self.data_history[key[0]], color='#00d4ff', linewidth=1.5)
        frame.ax.fill_between(x, self.data_history[key[0]], alpha=0.3, color='#00d4ff')
        frame.line.figure.canvas.draw()