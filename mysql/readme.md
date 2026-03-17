## mysql

### 基本命令操作
- 
#### 启动: 
-  如果 Homebrew 安装的是带版本号的 formula（例如 mysql@8.0），用带版本名启动
    `brew services start mysql@8.0`
- 常见：如果是官方 pkg 安装（macOS x86_64 常见路径）
   `s`
- `service mysql start`

#### 链接
- 链接本机3386端口的数据库
  - ``mysql -uroot -p``
- 链接本机的其他端口
  - `mysql -uroot -proot  -P xxx`
- 链接其他主机的其他端口
  - `mysql -uroot -proot  -h xxx.xxx.xxx.xxx -P xxx`

#### 库操作

- create: `create database db_name;`
  - 创建时，设置编码与字符集: `create database db_name default character set utf8mb4 collate utf8_general_ci;`
- delete: `drop database db_name;`
- 查看库: `show databases;`
- 进入库: `use db_name;`
- 查看当前使用的数据库: `select database();`
- 查看当前使用的数据库的编码与字符集: `show create database db_name;`

#### 表操作
- 查看表: `show tables;`
- 创建表: 
    ```sql
        create table user (
          id int primary key auto_increment,
          name varchar(255) not null,
          age int not null
        );
    ````
- desc table_name; 查看表结构
- drop table_name; 删除表
- delete from table_name where true; // 删除表中全部数据
- alter table table_name auto_increment = 1; // 重置自增计数器
- rename table old_name to new_name; // 重命名表
- alert table table_name add column xxx varchar(255) not null;
- alter table users add column nick varchar(100) comment '昵称'; // 新增字段
- alter table users drop column nick; //删除字段
- show index from users; // 查看索引

##### 插入
- insert into table_name (field1, field2, field3) values (value1, value2, value3);
##### 查询
- select * from table_name;
##### 修改
- update table_name set field1 = value1, field2 = value2 where id = 1;
##### 删除
- delete from table_name where id = 1;
  
  
##### 字段约束
- primary key
- default
- unique: 唯一约束
- not null: 不能为空
- auto_increment: 自增

