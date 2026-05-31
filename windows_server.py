#!/usr/bin/env python3
"""
PC Monitor - 实时监控 Windows PC 的 CPU、内存、GPU、磁盘性能
需要安装: pip install psutil flask
运行: python windows_server.py
然后在浏览器打开 http://localhost:5000
"""
from flask import Flask, render_template, jsonify
from windows_monitor import get_all

app = Flask(__name__)

@app.route('/')
def index():
    return render_template('index.html')

@app.route('/data')
def data():
    return jsonify(get_all())

if __name__ == '__main__':
    print("=" * 50)
    print("PC Monitor 已启动")
    print("请在浏览器打开: http://localhost:5000")
    print("=" * 50)
    app.run(host='0.0.0.0', port=5000, debug=False, threaded=True)