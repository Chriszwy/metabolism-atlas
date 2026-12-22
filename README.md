# metabolism-atlas
An interactive biochemistry atlas for exploring metabolic pathways and their regulation across the cell.
Metabolism across the cell v4.6  |  使用指南

① 看图谱、查通路、玩游戏
先把压缩包完整解压到普通文件夹，双击 Atlas.html。可以用近期版本的 Edge、Chrome 或 Safari。电脑无需安装 Python，也不需要联网。不要在微信预览、压缩包预览或文本编辑器中打开。若默认应用不是浏览器，请右击文件，选择打开方式和浏览器。外部参考文献链接需要联网。

试试看
• 选 Animal cell → Cytosol → Regulation → Tissue 选 Liver → Circuits → Hepatic hormone circuit → Open circuit，比较胰高血糖素与胰岛素。用 + 放大，拖动画布，用 Fit 回到全图。
• 在 Cytosol 点 Find a route → From glucose to lactate，按 Next reaction 逐步追踪。Regulation 的激活和抑制连线表示调节作用，不代表物质流动。
• 选 Play Two Carbons，逐句阅读或点“展开本幕全文”，再点击行动或按数字键 1–4。读完结局后可回图谱复习。关闭游戏会暂停配乐。
• 游戏会尝试把记录存在当前浏览器。请尽量用同一浏览器、同一路径打开 Atlas.html。换文件位置、切换浏览器、使用隐私窗口、清除站点数据或切换至 AI 模式可能看不到原来的进度。

② 可选的 Ask Mito 问答
直接打开 Atlas.html 时，页面隐藏 AI 按钮。仅当想在网页内问答时才需要下列启动器。双击符合电脑类型的一个文件即可，不需要安装 Python、Go 或额外运行库。

    Mac（Apple 芯片或 Intel）      Mito-Mac
    Windows（Intel / AMD 64 位）  Mito-Windows.exe
    Windows（ARM64）              Mito-Windows-ARM64.exe

请让启动器和同包原名 Atlas.html 保持在同一文件夹。启动器会核对网页内容，不能和其他版本混用。程序未做 Windows 发行商签名或 Apple 开发者公证。请只在确认来源且电脑策略允许时使用。如系统拦截，请直接打开 Atlas.html，离线学习不受影响，无需关闭系统保护。

启动后保持终端窗口打开，使用新打开的浏览器标签页。如果浏览器未自动打开，请把窗口里的 127.0.0.1 地址复制到浏览器，请勿分享该地址。点击 Ask Mito，选择服务，填写自己的 API key 和可用模型。配置成功仅表示已在本机接受设置。实际提问需要联网，会使用服务商的 API 额度。

程序仅监听本机，密钥保存在本次运行的内存中。提问时会将问题、相关页面摘录、选中内容和最多 6 条近期对话发送至你选择的服务商。不要输入敏感信息。可从设置中点 Disconnect 断开。结束后回到启动器窗口按 Control+C（Windows 用 Ctrl+C）退出并关闭网页。关闭网页本身不会结束程序。每次启动的本地地址会变化，建议游戏固定从 Atlas.html 进入。

只分享离线版时，单独发送 Atlas.html 即可。重新分发启动器时请一并保留下方许可说明。

Go standard library and bundled Go components
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
