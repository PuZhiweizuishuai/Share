![logo](/img/logo.png)

# 分享点啥 Share

**局域网文件分享工具 LAN file sharing tool（你要是部署在公网也行，估计有安全问题**

## 开发原因

开发这个小工具主要是为了方便我在局域网内对于多设备间进行文本文件共享。以前我在手机上看到的东西，想要发给电脑，都是用的 QQ 的手机和电脑间的文件传输。但有时候又不想打开电脑 QQ，这时候传文本就很难受了，一时也想不到什么好办法。对于文件还好，直接用 ftp，但是对于文字就不怎么好用了，于是我就搞了一个这个，部署在树莓派上，有什么文本想法，直接发到这个上面就好。极大的方便了我多设备间的文本共享。

音乐解密模块来自：[https://github.com/ix64/unlock-music](https://github.com/ix64/unlock-music)

## 截图 screenshot

### 分享列表



![分享列表](/img/share.png)

### 文件列表



![文件管理](/img/filelist.png)

### Vditor Markdown 编辑器



![vditor](/img/vditor.png)

### wangeditor HTML 编辑器



![wangeditor](/img/wangeditor.png)

### 编辑器切换设置



![setting](/img/setting.png)

## 快速运行

### Go 版本 (推荐)

运行环境：Go 1.19+

后端： Go + Gin

数据库： Mysql

前端框架： Vue + vuetifyjs



```
cd Share/Go

powershell -ExecutionPolicy Bypass -File ./build.ps1
```

### Spring 版本 (**已弃用停更**)

运行环境：Java 17

后端： Spring Boot + JPA

数据库： Mysql

前端框架： Vue + vuetifyjs



```
cd Share
mvn clean package
java -jar share-*.jar
```

你也可以直接下载运行

[https://github.com/PuZhiweizuishuai/Share/releases](https://github.com/PuZhiweizuishuai/Share/releases)

中国大陆下载加速

[https://gitee.com/puzhiweizuishuai/Share/releases](https://gitee.com/puzhiweizuishuai/Share/releases)

## 使用指南

初始账号 admin，密码为 123456

第一次使用请到 sysinfo 目录下尽快更改

**第一次使用请到设置页面配置编辑器，不然可能出现不显示编辑器的问题**

如果忘记密码：

最新的 Go 版本支持命令行重置密码功能，使用方法如下：



```
# 查看帮助
./share-go-windows-amd64.exe -h

# 重置管理员账号为初始状态（admin/123456），不启动服务
./share-go-windows-amd64.exe -reset-password
```

重置密码后，需要重新登录才能生效。

## 文件管理（网盘式）

文件管理页面已重构为网盘式交互：支持多级文件夹、跨目录搜索（文件名 / 标签名）、按类型与标签筛选、按时间 / 名称 / 大小排序、列表 / 网格视图切换、批量移动 / 打标签 / 删除、上传文件到当前目录以及原有分享功能。

### 数据库平滑升级

Go 后端内置版本化迁移器（`schema_migration` 表记录版本），启动服务或执行迁移命令时会自动完成：



1. 为 `file_table` 增加 `folder_id` 字段，旧文件统一回填到根目录（0），原有数据与 `tag_table` 分享标签完全保留；

2. 新建 `file_folder_table`（文件夹）、`file_tag_table`（文件标签）、`file_tag_rel_table`（文件 - 标签关联）及相应索引；

3. SQLite 数据库在真正执行迁移前会通过 `VACUUM INTO` 自动生成完整备份（`share.db.bak-年月日-时分秒`），迁移失败会中止启动并保留原库；

4. MySQL 请在迁移前自行使用 `mysqldump` 备份，迁移语句均为幂等的 `IF NOT EXISTS` / 存在性判断，可安全重复执行。

也可以只执行迁移不启动服务：



```
./share-go-windows-amd64.exe -migrate
```

旧版导出包仍可通过数据迁移页面导入；新版导出包会额外包含文件夹、文件标签及关联数据。

默认 SQLite 无需任何额外操作，直接启动即可平滑升级。

## AI 功能配置指南

使用 AI 功能需要配置 AI API 接口，现在本项目使用的是 Cloudflare Workers 提供的 AI 调用能力，免费账户每天有一万次调用额度，非常够用

使用的 Workers 代码如下



```
  
export default {
  async fetch(request, env) {
    /**
     * 设置为自己的密钥
     */
    const secretKey = "";
    /***
     * 跨域配置
     */
    const corsHeaders = {
      "Access-Control-Allow-Origin": "*",
      "Access-Control-Allow-Methods": "GET,HEAD,POST,OPTIONS",
      "Access-Control-Max-Age": "86400",
    };

    async function handleOptions(request) {
      if (
        request.headers.get("Origin") !== null &&
        request.headers.get("Access-Control-Request-Method") !== null &&
        request.headers.get("Access-Control-Request-Headers") !== null
      ) {
        // Handle CORS preflight requests.
        return new Response(null, {
          headers: {
            ...corsHeaders,
            "Access-Control-Allow-Headers": request.headers.get(
              "Access-Control-Request-Headers"
            ),
          },
        });
      } else {
        // Handle standard OPTIONS request.
        return new Response(null, {
          headers: {
            Allow: "GET, HEAD, POST, OPTIONS",
          },
        });
      }
    }
    /**
     * 文字转图片
     */
    async function text2Image(userInput) {
      if (userInput.strength == null || userInput.strength == undefined) {
        userInput.strength = 1
      }
      if (userInput.guidance == null || userInput.guidance == undefined) {
        userInput.guidance = 7.5
      }
      const inputs = {
        prompt: userInput.prompt,
        guidance: userInput.guidance,
        strength: userInput.strength
      };
      const response = await env.AI.run(
        '@cf/stabilityai/stable-diffusion-xl-base-1.0',
        inputs,
      );
      return response;
    }

    /**
     * 翻译
     * @param userInput 用户输入参数
     */
    async function fanyi(userInput) {
      const inputs = {
        text: userInput.text,
        source_lang: userInput.sourceLang,
        target_lang: userInput.targetLang,
      }
      const response = await env.AI.run('@cf/meta/m2m100-1.2b', inputs);
      return { inputs, response }
    }

    /**
     * 摘要生成
     * 
    */
   async function bartText(userInput) {
    const response = await env.AI.run("@cf/facebook/bart-large-cnn", {
      input_text: userInput.inputText,
      max_length: userInput.maxLength
    });
    return response;
   }

    // 具体逻辑
    const url = new URL(request.url);
    
    if (request.method === 'OPTIONS') {
      const headers = {
        'Access-Control-Allow-Credentials': 'true',
        'Access-Control-Allow-Headers': 'Access-Control-Allow-Headers, Origin,Accept, X-Requested-With, Content-Type, Access-Control-Request-Method, Access-Control-Request-Headers',
        'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE, OPTIONS', // 允许的方法
        'Access-Control-Max-Age': '86400', // 预检结果缓存时间，单位秒
      };
      // 根据请求来源设置允许访问的来源

      headers['Access-Control-Allow-Origin'] = '*'; // 默认允许所有来源访问
    
  
      // 返回预检响应
      return new Response(null, {
        headers: headers
      });
    }
  


    if (request.method === "POST") {
      //headers.set('Access-Control-Allow-Origin', '*');
      const contentType = request.headers.get("content-type");
      if (contentType.includes("application/json")) {
        // 读取用户请求
        const userInput = await request.json();
        // API认证
        if (userInput.secretKey !== secretKey) {
          return Response.json({ "msg" : "key error!" });
        }
        // 区分功能
        // 文字转图片
        if (url.pathname === '/api/text2image') {
          const img = await text2Image(userInput);
          return new Response(img, {
            headers: {
              'Access-Control-Allow-Credentials': 'true',
              'Access-Control-Allow-Headers': 'Access-Control-Allow-Headers, Origin,Accept, X-Requested-With, Content-Type, Access-Control-Request-Method, Access-Control-Request-Headers',
              'Access-Control-Allow-Origin':  '*',
              'content-type': 'image/png',
            },
          });
          // 翻译
        } else if (url.pathname === '/api/fanyi') {
          const res = await fanyi(userInput);
          return new Response(JSON.stringify(res), {
            headers: {
              'Access-Control-Allow-Credentials': 'true',
              'Access-Control-Allow-Headers': 'Access-Control-Allow-Headers, Origin,Accept, X-Requested-With, Content-Type, Access-Control-Request-Method, Access-Control-Request-Headers',
              'Access-Control-Allow-Origin':  '*',
              'content-type': 'application/json; charset=UTF-8',
            },
          })
        } else if (url.pathname === '/api/bart') {
          const res = await bartText(userInput)
          return new Response(JSON.stringify(res), {
            headers: {
              'Access-Control-Allow-Credentials': 'true',
              'Access-Control-Allow-Headers': 'Access-Control-Allow-Headers, Origin,Accept, X-Requested-With, Content-Type, Access-Control-Request-Method, Access-Control-Request-Headers',
              'Access-Control-Allow-Origin':  '*',
              'content-type': 'application/json; charset=UTF-8',
            }
          })
        }
      }
    }
  },
};
```

之后再 sysinfo 页面，配置相关 API 设置即可

格式如下



```
{
      "text2Image": "https://*/api/text2image",
      "fanyi": "https://*/api/fanyi",
      "bart": "https://*/api/bart",
      "secretKey": " "
}
```

## 注意

文件上传服务默认最大上传文件大小为 100M，如需扩大，可以进入设置进行修改

## 更新

### 2026-12-24

支持多账号体系

支持网盘化文件管理

### 2025-02-15

依赖升级

### 2024-10-16

修复文件列表在删除文件后显示列表出错的 BUG

依赖升级

### 2024-06-28

新增 AI 画图，翻译，摘要生成功能

### 2024-06-04

新增访问日志增加设备信息记录

### 2024-05-25

新增访问日志功能

### 2024-05-11

增加对外分享功能

### 2024-05-09

升级前端为 Vue3 与 Vuetify3，重新构建全新前端

升级后端 Java 版本为 Java17

增加安全访问控制选项

### 2020-12-8

优化文件上传大小设置，更新依赖，添加音乐解密模块