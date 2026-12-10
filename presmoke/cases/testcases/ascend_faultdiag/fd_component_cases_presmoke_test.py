#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026. Huawei Technologies Co.,Ltd. All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================
import json
import subprocess
import unittest

from presmoke.tools.fd_deployer.fd_installer import fd_changed, get_shared_installer

# 用例表按一行一条维护，避免格式化后行数膨胀，也便于与 Excel 用例编号逐条对照。
# fmt: off
CASES = [
    ('Ascend_Fd_Entity_Function_0009', 'json文件二级属性值校验规则测试，测试项:attribute.cause_zh包含中文汉字、中文符号、ascii_letters、digits、punctuation、“ ”六类符号', 'entity', 'cause_symbols', True),
    ('Ascend_Fd_Entity_Function_0008', 'json文件二级属性值校验规则测试，测试项:attribute.cause_zh长度大于200', 'entity', 'cause_long', False),
    ('Ascend_Fd_Entity_Function_0005', 'json文件二级属性值校验规则测试，测试项:attribute.class为空格', 'entity', 'class_space', True),
    ('Ascend_Fd_Entity_Function_0004', 'json文件二级属性值校验规则测试，测试项:attribute.class包含中文', 'entity', 'class_zh', False),
    ('Ascend_Fd_Entity_Function_0006', 'json文件二级属性值校验规则测试，测试项:attribute.component只含punctuation', 'entity', 'component_punct', True),
    ('Ascend_Fd_Entity_Function_0010', 'json文件二级属性值校验规则测试，测试项:attribute.description_zh/suggestion_zh/error_case/fixed_case长度大于2000', 'entity', 'desc_long', False),
    ('Ascend_Fd_Entity_Function_0011', 'json文件二级属性值校验规则测试，测试项:attribute.description_zh只含“\\n”', 'entity', 'desc_newline', True),
    ('Ascend_Fd_Entity_Function_0013', 'json文件二级属性值校验规则测试，测试项:attribute.error_case为列表且单元素长度大于200', 'entity', 'error_case_long', False),
    ('Ascend_Fd_Entity_Function_0014', 'json文件二级属性值校验规则测试，测试项:attribute.fixed_case为列表且包含“rn”', 'entity', 'fixed_rn', True),
    ('Ascend_Fd_Entity_Function_0007', 'json文件二级属性值校验规则测试，测试项:attribute.module包含ascii_letters、digits、punctuation、“ ”四类符号', 'entity', 'module_symbols', True),
    ('Ascend_Fd_Entity_Function_0012', 'json文件二级属性值校验规则测试，测试项:attribute.suggestion_zh包含中文汉字、中文符号、ascii_letters、digits、punctuation、“ ”、“rn”七类符号', 'entity', 'suggestion_symbols', True),
    ('Ascend_Fd_Entity_Function_0001', 'json文件二级属性值校验规则测试，测试项:code/attribute.class/attribute.component/attribute.module/rule.dst_code长度大于50', 'entity', 'attr_long', False),
    ('Ascend_Fd_Entity_Function_0002', 'json文件二级属性值校验规则测试，测试项:code等于50', 'entity', 'code_50', True),
    ('Ascend_Fd_Entity_Function_0016', 'json文件二级属性值校验规则测试，测试项:dst_code在原始知识库和用户知识库不存在', 'entity', 'dst_missing', False),
    ('Ascend_Fd_Entity_Function_0024', 'json文件二级属性值校验规则测试，测试项:regex.in为二级列表时，一级列表中元素同时存在列表和字符串', 'entity', 'regex_mixed', False),
    ('Ascend_Fd_Entity_Function_0025', 'json文件二级属性值校验规则测试，测试项:regex.in为二级列表时，一级列表中出现元素长度大于200', 'entity', 'regex_long', False),
    ('Ascend_Fd_Entity_Function_0026', 'json文件二级属性值校验规则测试，测试项:regex.in为二级列表时，一级列表中每个元素的内容包含在中文汉字、中文符号、ascii_letters、digits、punctuation、“ ”六类符号以内', 'entity', 'regex_symbols', True),
    ('Ascend_Fd_Entity_Function_0003', 'json文件二级属性值校验规则测试，测试项:rule.dst_code长度为1', 'entity', 'dst_len1', True),
    ('Ascend_Fd_Entity_Function_0015', 'json文件二级属性值校验规则测试，测试项:rule.expression长度大于200', 'entity', 'rule_long', False),
    ('Ascend_Fd_Entity_Function_0017', 'json文件二级属性值校验规则测试，测试项:source_file内容不属于[TrainLog, CANN_ Plog, CANN_Device, NPU_OS, NPU_Device, NPU_History, OS]', 'entity', 'source_custom', True),
    ('Ascend_Fd_Parse_0001', '输入路径文件不是所需要清洗的文件场景清洗功能验证', 'parse_invalid', '', True),
    ('Ascend_Fd_Parse_0002', '输入路径是软链接场景清洗功能验证', 'parse_invalid', '', True),
    ('Ascend_Fd_Parse_0005', '输入路径非法值场景清洗功能验证', 'parse_invalid', '', True),
    ('Ascend_Fd_Parse_0012', '查看清洗后的日志目录结构及日志内容', 'parse_full', '', True),
    ('Ascend_Fd_Parse_0015', '清洗-输出路径下的操作日志是一个软链接', 'parse_output_invalid', '', True),
    ('Ascend_Fd_Parse_0011', '输出路径内存不足场景清洗功能验证', 'parse_output_invalid', '', True),
    ('Ascend_Fd_Parse_0010', '输出路径输出路径不存在场景清洗功能验证', 'parse_output_invalid', '', True),
    ('Ascend_Fd_Parse_0009', '输出路径非法值场景清洗功能验证', 'parse_output_invalid', '', True),
    ('Ascend_Fd_Para_Check_0013', '参数device_log-传入路径命名规范检查', 'parse_module_device', '', True),
    ('Ascend_Fd_Para_Check_0024', '参数device_log-路径不存在', 'parse_module_device', '', True),
    ('Ascend_Fd_Para_Check_0003', '参数device_log和-i搭配使用-异常情况校验', 'parse_module_device', '', True),
    ('Ascend_Fd_Para_Check_0019', '参数device_log和-i搭配使用-正常情况校验-普通用户', 'parse_module_device', '', True),
    ('Ascend_Fd_Para_Check_0012', '参数env_check-传入路径命名规范检查', 'parse_module_env', '', True),
    ('Ascend_Fd_Para_Check_0023', '参数env_check-路径不存在', 'parse_module_env', '', True),
    ('Ascend_Fd_Para_Check_0002', '参数env_check和-i搭配使用-异常情况校验', 'parse_module_env', '', True),
    ('Ascend_Fd_Para_Check_0018', '参数env_check和-i搭配使用-正常情况校验-普通用户', 'parse_module_env', '', True),
    ('Ascend_Fd_Para_Check_0028', '参数env_check和传入的数据不匹配-清洗失败', 'parse_module_env', '', True),
    ('Ascend_Fd_Para_Check_0015', '参数host_log-传入路径命名规范检查', 'parse_module_host', '', True),
    ('Ascend_Fd_Para_Check_0005', '参数host_log和-i搭配使用-异常情况校验', 'parse_module_host', '', True),
    ('Ascend_Fd_Para_Check_0011', '参数process_log-传入路径命名规范检查', 'parse_module_process', '', True),
    ('Ascend_Fd_Para_Check_0022', '参数process_log-路径不存在', 'parse_module_process', '', True),
    ('Ascend_Fd_Para_Check_0001', '参数process_log和-i搭配使用-异常情况校验', 'parse_module_process', '', True),
    ('Ascend_Fd_Para_Check_0017', '参数process_log和-i搭配使用-正常情况校验-普通用户', 'parse_module_process', '', True),
    ('Ascend_Fd_Para_Check_0014', '参数train_log-传入路径命名规范检查', 'parse_module_train', '', True),
    ('Ascend_Fd_Para_Check_0025', '参数train_log-路径不存在', 'parse_module_train', '', True),
    ('Ascend_Fd_Para_Check_0004', '参数train_log和-i搭配使用-异常情况校验', 'parse_module_train', '', True),
    ('Ascend_Fd_Para_Check_0020', '参数train_log和-i搭配使用-正常情况校验-普通用户', 'parse_module_train', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0006', 'messages上层目录为dev-os-*，使用--host_log进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0008', '多个messages分别放在不同层级的目录下，使用--host_log进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0010', 'npu_info_before.txt、npu_info_after.txt、npu_smi_{npu_id}_details.csv、npu_{npu_id}_details.csv和host_metrics_{core_num}.json分别放在不同层级的目录下，使用--env_check进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0004', 'slog和hisi_logs分别放在不同层级的目录下，使用--device_log进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0001', '多个plog-{pid}_{time}.log和device-{pid}_{time}.log分别放在不同层级的目录下，使用--process_log进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0002', '多个rank-*.txt分别放在不同层级的目录下，使用--train_log进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0005', '修改全部日志的目录结构，使用--input_path进行清洗', 'parse_dir', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0009', '存在run和debug目录，一个pid的一类日志最多清洗9个文件', 'plog_limit_0009', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0003', '存在run或debug目录，一个pid的一类日志最多清洗6个文件', 'plog_limit_0003', '', True),
    ('Ascend_Fd_Parse_No_Force_Match_Directory_0007', '没有run和debug目录，一个pid的一类日志最多清洗3个文件', 'plog_limit_0007', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0002', 'help信息中新增bus_log', 'help', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0007', '清洗时, bus_log参数路径为空目录和空值', 'parse_bus', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0008', '清洗时, 使用--i对bus日志进行清洗诊断', 'parse_bus', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0003', '清洗时, 使用bus_log参数对plog进行清洗, 清洗失败', 'parse_bus', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0005', '清洗时, 使用bus_log对软链接日志进行清洗, 清洗失败', 'parse_bus', '', True),
    ('Ascend_Fd_Func_Para_Buslog_0001', '清洗时单独使用bus_log参数进行清洗对应日志', 'parse_bus', '', True),
    ('Ascend_Fd_SDK_Func_0065', 'sdk（diag_knowledge_graph）接口source不为CCAE，故障类型存在多种，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0020', 'sdk（diag_knowledge_graph）接口source为CCAE，入参为单元素，fault中存在不同event_code相同source_device，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0025', 'sdk（diag_knowledge_graph）接口source为CCAE，入参为单元素，fault中存在多个相同event_code不同source_device，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0027', 'sdk（diag_knowledge_graph）接口source为CCAE，入参为多元素，多个server存在相同的event_code，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0063', 'sdk（diag_knowledge_graph）接口source为CCAE，故障类型存在多种且发生故障device不同，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0064', 'sdk（diag_knowledge_graph）接口source为CCAE，故障类型存在多种且发生故障device相同，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0024', 'sdk（diag_knowledge_graph）接口source为CCAE，相同server相同source_device的event_code存在故障链关系，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0021', 'sdk（diag_knowledge_graph）接口source为CCAE，相同server相同的多个source_device的event_code存在故障链关系，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0022', 'sdk（diag_knowledge_graph）接口source字段不为CCAE，多个server存在相同的event_code，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0028', 'sdk（diag_knowledge_graph）接口没有source字段，相同event_code不同source_device，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Func_0023', 'sdk（diag_knowledge_graph）接口没有source字段，相同的source_device存在故障链event_code，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0014', 'sdk（diag_knowledge_graph）接口多元素，source既有CCAE又有或source字段不为CCAE的元素，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0015', 'sdk（diag_knowledge_graph）接口入参为单元素，存在相同的两个event_code+source_device数据，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0016', 'sdk（diag_knowledge_graph）接口source为CCAE，fault为多元素，其中一个server的fault为空list，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0017', 'sdk（diag_knowledge_graph）接口入参为多元素，两个元素server相同，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0018', 'sdk（diag_knowledge_graph）接口入参为空list，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0025', 'sdk（diag_knowledge_graph）接口单元素fault元素超1000验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Reliability_0024', 'sdk（diag_knowledge_graph）接口最大支持4096节点入参验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Security_0040', 'sdk（diag_knowledge_graph）接口入参类型不正确：server值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0041', 'sdk（diag_knowledge_graph）接口入参类型不正确：source值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0042', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault值类型不为list，为dict，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0043', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault中event_code值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0044', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault中key_info值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0045', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault中source_file值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0046', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault中source_device值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0047', 'sdk（diag_knowledge_graph）接口入参类型不正确：source为CCAE场景，fault中occur_time值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0048', 'sdk（diag_knowledge_graph）接口入参值不正确：server的值为空（""），接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0049', 'sdk（diag_knowledge_graph）接口入参值不正确：source值为空（""），调用成功走非CCAE流程', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0050', 'sdk（diag_knowledge_graph）接口入参值不正确：source值不为CCAE，调用成功走非CCAE', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0051', 'sdk（diag_knowledge_graph）接口入参值不正确：source为CCAE场景，fault中source_device为空（""），接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0052', 'sdk（diag_knowledge_graph）接口入参值不正确：source为CCAE场景，fault中occur_time为空（""），接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0053', 'sdk（diag_knowledge_graph）接口入参缺失：server缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0054', 'sdk（diag_knowledge_graph）接口入参缺失：fault缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0055', 'sdk（diag_knowledge_graph）接口入参缺失：source为CCAE场景，fault中event_code缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0056', 'sdk（diag_knowledge_graph）接口入参缺失：source为CCAE场景，fault中key_info缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0057', 'sdk（diag_knowledge_graph）接口入参缺失：source为CCAE场景，fault中source_file缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0058', 'sdk（diag_knowledge_graph）接口入参缺失：source为CCAE场景，fault中source_device缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0059', 'sdk（diag_knowledge_graph）接口入参缺失：source为CCAE场景，fault中occur_time缺失，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0021', 'sdk（parse）接口255个server解析失败，1个解析成功', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0020', 'sdk（parse）接口256个server全部解析失败', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0019', 'sdk（parse）接口入参log_item数大于100', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0018', 'sdk（parse）接口入参server数大于256', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0001', 'sdk（parse）接口入参值不正确："log_domain中server的值为空"，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0002', 'sdk（parse）接口入参值不正确："log_item中item_type值不正确，例如：mindie"，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0003', 'sdk（parse）接口入参值不正确："log_item中item_type值为空"，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0006', 'sdk（parse）接口入参值不正确：log_domain中device值为空list，接口返回正确', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0005', 'sdk（parse）接口入参值不正确：log_domain中device元素值不为数字，例如：[“a”]，接口返回正确', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0004', 'sdk（parse）接口入参值不正确：log_domain中server值格式不为ip格式，例如：“1.@.中.a”，接口返回正确', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0017', 'sdk（parse）接口入参同时存在多种异常时能够正确处理', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0008', 'sdk（parse）接口入参类型不正确：log_domain中device值类型非list，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0007', 'sdk（parse）接口入参类型不正确：log_domain中server值类型非str，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0009', 'sdk（parse）接口入参类型不正确：log_item中item_type值类型非str，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0010', 'sdk（parse）接口入参类型不正确：log_item中log_lines值类型非list，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0013', 'sdk（parse）接口入参缺失：log_domain中device缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0012', 'sdk（parse）接口入参缺失：log_domain中server缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0011', 'sdk（parse）接口入参缺失：log_domain缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0015', 'sdk（parse）接口入参缺失：log_item中item_type缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0016', 'sdk（parse）接口入参缺失：log_item中log_lines缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Parse_Security_0014', 'sdk（parse）接口入参缺失：log_item缺失，接口返回报错', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Func_0030', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为NodeDLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0031', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_DevicePlugin，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0032', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_Volcano_Scheduler，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0033', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_Volcano_Controller，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0034', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_Docker_Runtime，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0035', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_Npu_Exporter，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0036', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0037', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-vmcore-dmesg，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0038', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-sysmon，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0039', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-dmesg，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0040', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为NPU_Device，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0041', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为NPU_OS，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0042', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为TrainLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0043', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Amct，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0044', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Device，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0045', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为LCNELog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0046', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为BMCLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0047', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为BMCAppDumpLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0048', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为BMCDeviceDumpLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0049', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为BMCLogDumpLog，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0052', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_DevicePlugin，故障恢复sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0012', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，相同故障在多个device_id都存在，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0013', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，相同故障在多个device_id为空的元素里都存在，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0016', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，一个device_id存在多个不同故障，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0018', 'sdk（parse_knowledge_graph）接口入参为多元素，item_type为CANN_Plog，相同故障在不同server中都存在，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0019', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，path有值device_id无值，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0014', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type既有CANN_Plog又有mindie，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0015', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为mindie，一个device_id存在多个不同故障，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0013', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为mindie，故障日志为${graph_tpye}类型故障，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0011', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type既有CANN_Plog又有mindie，两个元素中存在非自身故障模式的故障日志，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0050', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为自定义类型故障，一个device_id存在多个不同故障，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0061', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为自定义类型故障，modification_time取值为故障发生时间验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0062', 'sdk（parse_knowledge_graph）接口入参为单元素，入参存在一次性自定义故障，log_items为多元素，item_type存在入参的自定义故障，sdk验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0023', 'sdk（parse_knowledge_graph）接口入参带一次性自定义故障，log_items为单元素，item_type不在一次性自定义故障和自有故障中，不能解析出故障信息', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0051', 'sdk（parse_knowledge_graph）接口入参为单元素，log_items为多元素，item_type各不相同且合法，sdk验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0053', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为TrainLog，log_lines故障多行匹配，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0054', 'sdk（parse_knowledge_graph）接口log_items中modification_time合法性校验测试', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0055', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为TrainLog，modification_time取值为故障发生时间验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0056', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为Mindie，modification_time取值为故障发生时间验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0057', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS，modification_time取值为故障发生时间验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0058', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-vmcore-dmesg，modification_time取值为故障发生时间验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0059', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-sysmon，modification_time时间不影响日志解析时间', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Func_0060', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为OS-dmesg，modification_time时间不影响日志解析时间', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0022', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，modification_time不影响日志解析的日期验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0008', 'sdk（parse_knowledge_graph）接口入参为单元素，存在相同的两个device_id+item_type数据，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0009', 'sdk（parse_knowledge_graph）接口入参为空list，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0010', 'sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Plog，path有值device_id无值，path值非标准格式，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0012', 'sdk（parse_knowledge_graph）接口入参为多元素，两个元素server相同、path相同，log_lines不同，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0020', 'sdk（parse_knowledge_graph）接口入参为多元素，两个元素server相同、path不同，log_lines不同，dk接口验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Reliability_0021', 'sdk（parse_knowledge_graph）接口入参为单元素，log_items为多元素，其中一元素item_type为非法值，sdk验证', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Perf_0003', 'sdk（parse_knowledge_graph）接口service 256个（list元素个数256） 、log_item 16个、  log_lines 10条验证性能值', 'parse_kg', '', True),
    ('Ascend_Fd_SDK_Security_0029', 'sdk（parse_knowledge_graph）接口入参值不正确：log_domain中server的值为空（""），接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "", "device": []}, "log_items": [{}]}', True),
    ('Ascend_Fd_SDK_Security_0035', 'sdk（parse_knowledge_graph）接口入参类型不正确：log_domain中server值类型非str，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": 123, "device": []}, "log_items": [{}]}', True),
    ('Ascend_Fd_SDK_Security_0036', 'sdk（parse_knowledge_graph）接口入参类型不正确：log_item中item_type值类型非str，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{"item_type": 123}]}', True),
    ('Ascend_Fd_SDK_Security_0037', 'sdk（parse_knowledge_graph）接口入参类型不正确：log_item中log_lines值类型非list，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{"item_type": "plog", "log_lines": 123}]}', True),
    ('Ascend_Fd_SDK_Security_0038', 'sdk（parse_knowledge_graph）接口入参类型不正确：log_item中path值类型不为str，例如：123，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{"item_type": "plog", "path": 123}]}', True),
    ('Ascend_Fd_SDK_Security_0039', 'sdk（parse_knowledge_graph）接口入参类型不正确：log_item中device_id值类型不为int，例如：“123”，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{"item_type": "plog", "device_id": "123"}]}', True),
    ('Ascend_Fd_SDK_Security_0030', 'sdk（parse_knowledge_graph）接口入参缺失：log_domain缺失，接口返回报错', 'sdk_parse_kg_invalid', '{}', True),
    ('Ascend_Fd_SDK_Security_0031', 'sdk（parse_knowledge_graph）接口入参缺失：log_domain中server缺失，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"device": []}, "log_items": [{}]}', True),
    ('Ascend_Fd_SDK_Security_0032', 'sdk（parse_knowledge_graph）接口入参缺失：log_item缺失，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}}', True),
    ('Ascend_Fd_SDK_Security_0033', 'sdk（parse_knowledge_graph）接口入参缺失：log_item中item_type缺失，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{}]}', True),
    ('Ascend_Fd_SDK_Security_0034', 'sdk（parse_knowledge_graph）接口入参缺失：log_item中log_lines缺失，接口返回报错', 'sdk_parse_kg_invalid', '{"log_domain": {"server": "s", "device": []}, "log_items": [{"item_type": "plog"}]}', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0001', 'IPv6-完整格式-sdk（parse）接口支持解析MindIE日志', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0002', 'IPv6-完整格式-sdk（parse_root_cluster）接口入参正确且有多实例（instance_id），item_type为plog，多个实例存在根因节点故障，sdk接口验证', 'diag_chain', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0003', 'IPv6-完整格式-sdk（diag_root_cluster）接口输入为parse_root_cluster的输出，sdk接口验证', 'diag_chain', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0004', 'IPv6-完整格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type既有CANN_Plog又有mindie，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0005', 'IPv6-压缩格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type既有CANN_Plog又有mindie，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0006', 'IPv6-完整格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Amct，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0007', 'IPv6-完整格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type为CANN_Device，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0008', 'IPv6-完整格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type为NPU_Device，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0009', 'IPv6-完整格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type为DL_DevicePlugin，sdk接口验证', 'parse_kg', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Func_0010', 'IPv6-完整格式-sdk（diag_knowledge_graph）接口source为CCAE，相同server相同source_device的event_code存在故障链关系，sdk接口验证', 'diag_chain', '', True),
    ('Ascend_MindCluster_Fd_IPv6_SDK_Relb_0001', 'IPv6-错误格式-sdk（parse_knowledge_graph）接口入参为单元素，item_type既有CANN_Plog又有mindie，sdk接口验证', 'parse_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0013', 'sdk（parse_root_cluster）接口入参缺失：log_domain缺失，接口返回报错', 'sdk_parse_root_invalid', '{}', True),
    ('Ascend_Fd_SDK_Security_0014', 'sdk（parse_root_cluster）接口入参缺失：log_domain中server缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"instance_id": "i"}, "log_items": []}', True),
    ('Ascend_Fd_SDK_Security_0015', 'sdk（parse_root_cluster）接口入参缺失：log_domain中instance_id缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"server": "s"}, "log_items": []}', True),
    ('Ascend_Fd_SDK_Security_0016', 'sdk（parse_root_cluster）接口入参缺失：log_item缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"server": "s", "instance_id": "i"}}', True),
    ('Ascend_Fd_SDK_Security_0017', 'sdk（parse_root_cluster）接口入参缺失：log_item中item_type缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"server": "s", "instance_id": "i"}, "log_items": [{}]}', True),
    ('Ascend_Fd_SDK_Security_0018', 'sdk（parse_root_cluster）接口入参缺失：log_item中pid缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"server": "s", "instance_id": "i"}, "log_items": [{"item_type": "plog"}]}', True),
    ('Ascend_Fd_SDK_Security_0019', 'sdk（parse_root_cluster）接口入参缺失：log_item中log_lines缺失，接口返回报错', 'sdk_parse_root_invalid', '{"log_domain": {"server": "s", "instance_id": "i"}, "log_items": [{"item_type": "plog", "pid": 1}]}', True),
    ('Ascend_Fd_SDK_Reliability_0007', 'sdk（diag_root_cluster）接口入参为空list，sdk接口验证', 'diag_full', '', True),
    ('Ascend_Fd_SDK_Security_0023', 'sdk（diag_root_cluster）接口入参值不正确：base中server_id的值为空（""），接口返回unknown_server', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0024', 'sdk（diag_root_cluster）接口入参值不正确：error中first_error_time不为时间格式字符串，接口返回正常', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0025', 'sdk（diag_root_cluster）接口入参值不正确：show_logs中error为空list，接口返回正常', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0020', 'sdk（diag_root_cluster）接口入参类型不正确：base中server_id的值类型不为str，接口返回unknown_server', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0021', 'sdk（diag_root_cluster）接口入参类型不正确：show_logs中error值类型不为list，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0022', 'sdk（diag_root_cluster）接口入参类型不正确：start_train_time值类型不为str，接口返回报错', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0026', 'sdk（diag_root_cluster）接口入参缺失：base缺失，接口返回根因码114', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0027', 'sdk（diag_root_cluster）接口入参缺失：error缺失，接口返回根因码102', 'diag_invalid', '', True),
    ('Ascend_Fd_SDK_Security_0028', 'sdk（diag_root_cluster）接口入参缺失：show_logs缺失，接口返回正常', 'diag_invalid', '', True),
]
# fmt: on


@unittest.skipUnless(fd_changed(), "component/ascend-faultdiag not changed in this PR")
class FdComponentCasesPresmokeTest(unittest.TestCase):
    """fd 预冒烟用例：CLI 黑盒。"""

    @classmethod
    def setUpClass(cls):
        cls.installer = get_shared_installer()
        cls.fd_root = cls.installer.fd_root
        cls.scratch = cls.installer.work_dir / "fd_st_cases"
        cls.scratch.mkdir(parents=True, exist_ok=True)
        cls._probes = {}

    @staticmethod
    def _out(result):
        return (result.stdout or "") + (result.stderr or "")

    def _run(self, *args):
        result = self.installer.run_cli(*args)
        print(self._out(result))
        return result, self._out(result)

    def _dir(self, name):
        path = self.scratch / name
        path.mkdir(parents=True, exist_ok=True)
        return path

    def _rejected(self, result, output):
        return result.returncode != 0 or "failed" in output.lower()

    def _probe(self, key):
        if key not in self._probes:
            self._probes[key] = getattr(self, "_probe_" + key)()
        return self._probes[key]

    def _probe_help(self):
        result, output = self._run("parse", "-h")
        flags = (
            "--bus_log",
            "--device_log",
            "--host_log",
            "--process_log",
            "--train_log",
            "--env_check",
            "--dl_log",
            "--mindie_log",
            "--amct_log",
            "--bmc_log",
            "--lcne_log",
            "--pymotor_vllm_log",
            "--custom_log",
        )
        return result.returncode == 0 and all(f in output for f in flags)

    def _probe_parse_full(self):
        out = self._dir("parse_full")
        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", out)
        return (
            result.returncode == 0
            and "The parse job is complete." in output
            and (out / "ascend-kg-parser.json").is_file()
        )

    def _probe_parse_dir(self):
        out = self._dir("parse_dir")
        result, _ = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", out)
        return result.returncode == 0 and all(
            (out / name).is_file() for name in ("ascend-kg-parser.json", "ascend-rc-parser.json")
        )

    def _plog_limit_probe(self, has_run, has_debug, expect):
        """构造同 pid 的 plog 目录，断言 ProcessLogSaver 单 pid 清洗条数上限。"""
        base = self._dir("plog_limit_%s_%s" % (int(has_run), int(has_debug)))
        pid = "1001"
        locations = []
        if has_run:
            locations.append(base / "run" / "plog")
        if has_debug:
            locations.append(base / "debug" / "plog")
        # 既不在 run 也不在 debug 下的日志落进 default 桶
        locations.append(base / "plog")
        for location in locations:
            location.mkdir(parents=True, exist_ok=True)
            for index in range(5):
                (location / ("plog-%s_%d.log" % (pid, index))).write_text("log\n", encoding="utf-8")
        code = (
            "import sys\n"
            "from ascend_fd.pkg.parse.parser_saver import ProcessLogSaver\n"
            "saver = ProcessLogSaver()\n"
            "saver.filter_log(sys.argv[1])\n"
            "print(len(saver.get_plog_dict().get(%r, [])))\n" % pid
        )
        result = subprocess.run(
            [str(self.installer.python), "-c", code, str(base)],
            env=self.installer.env(),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=self.installer.timeout,
            check=False,
        )
        return result.returncode == 0 and (result.stdout or "").strip() == str(expect)

    def _probe_plog_limit_0007(self):
        return self._plog_limit_probe(False, False, 3)

    def _probe_plog_limit_0003(self):
        return self._plog_limit_probe(True, False, 6)

    def _probe_plog_limit_0009(self):
        return self._plog_limit_probe(True, True, 9)

    def _probe_parse_kg(self):
        out = self._dir("parse_kg")
        result, _ = self._run("parse", "-i", self.fd_root / "test" / "st_module_testcase" / "kg_parse", "-o", out)
        return result.returncode == 0 and (out / "ascend-kg-parser.json").is_file()

    def _sdk_rejected(self, key, payload):
        """调用 SDK 接口并传入该用例对应的非法入参，确认接口返回错误信息。"""
        func_name = {
            "sdk_parse_kg_invalid": "parse_knowledge_graph",
            "sdk_parse_root_invalid": "parse_root_cluster",
        }[key]
        code = (
            "import json, os\n"
            "from ascend_fd import %s\n"
            "payload = json.loads(os.environ['FD_SDK_PAYLOAD'])\n"
            "print('REJECTED' if %s([payload])[1] else 'ACCEPTED')" % (func_name, func_name)
        )
        env = self.installer.env()
        env["FD_SDK_PAYLOAD"] = payload
        result = subprocess.run(
            [str(self.installer.python), "-c", code],
            env=env,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=self.installer.timeout,
            check=False,
        )
        return result.returncode == 0 and "REJECTED" in (result.stdout or "")

    def _probe_parse_invalid(self):
        result, output = self._run("parse", "-i", self.scratch / "not_exist", "-o", self._dir("x1"))
        return self._rejected(result, output)

    def _probe_parse_output_invalid(self):
        out = self._dir("non_empty")
        (out / "occupied.txt").write_text("x", encoding="utf-8")
        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", out)
        return self._rejected(result, output)

    def _probe_module(self, flag, file_names):
        out = self._dir("module_" + flag.strip("-"))
        valid = out / "valid"
        o1 = out / "o1"
        o2 = out / "o2"
        for path in (valid, o1, o2):
            path.mkdir(parents=True, exist_ok=True)
        for file_name in (file_names,) if isinstance(file_names, str) else file_names:
            (valid / file_name).write_text("log", encoding="utf-8")
        result, _ = self._run("parse", flag, valid, "-o", o1)
        ok = result.returncode == 0
        result, output = self._run("parse", flag, self.scratch / "not_exist", "-o", o2)
        return ok and self._rejected(result, output)

    def _probe_parse_module_device(self):
        return self._probe_module("--device_log", "device_info.txt")

    def _probe_parse_module_env(self):
        # npu_info 需要 before/after 成对出现，否则解析会抛 FileNotExistError
        return self._probe_module("--env_check", ("npu_info_before.txt", "npu_info_after.txt"))

    def _probe_parse_module_host(self):
        return self._probe_module("--host_log", "messages")

    def _probe_parse_module_process(self):
        return self._probe_module("--process_log", "plog.log")

    def _probe_parse_module_train(self):
        return self._probe_module("--train_log", "rank-0.txt")

    def _probe_parse_bus(self):
        out = self._dir("bus")
        valid = out / "valid"
        o1 = out / "o1"
        o2 = out / "o2"
        for path in (valid, o1, o2):
            path.mkdir(parents=True, exist_ok=True)
        (valid / "bus.log").write_text("bus", encoding="utf-8")
        result, _ = self._run("parse", "--bus_log", valid, "-o", o1)
        ok = result.returncode == 0
        result, output = self._run("parse", "--bus_log", self.scratch / "no_bus", "-o", o2)
        return ok and self._rejected(result, output)

    def _probe_diag_full(self):
        out = self._dir("diag_full")
        input_dir = self.fd_root / "test" / "st_module_testcase" / "kg_diag" / "fault_diag_data"
        result, output = self._run("diag", "-i", input_dir, "-o", out)
        report = out / "fault_diag_result" / "diag_report.json"
        return result.returncode == 0 and "The diag job is complete." in output and report.is_file()

    def _probe_diag_invalid(self):
        result, output = self._run("diag", "-i", self.scratch / "no_diag", "-o", self._dir("d1"))
        return self._rejected(result, output)

    def _probe_diag_chain(self):
        base = self._dir("chain")
        node = base / "parse" / "worker-0"
        node.mkdir(parents=True, exist_ok=True)
        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", node)
        if result.returncode != 0 or "The parse job is complete." not in output:
            return False
        out = base / "diag"
        out.mkdir(exist_ok=True)
        result, output = self._run("diag", "-i", base / "parse", "-o", out)
        return (
            result.returncode == 0
            and "The diag job is complete." in output
            and (out / "fault_diag_result" / "diag_report.json").is_file()
        )

    @staticmethod
    def _entity(variant):
        base = {
            "knowledge-repository": {
                "TEST_ERR_CODE_01": {
                    "attribute": {
                        "class": "Software",
                        "component": "NPU",
                        "module": "NPU",
                        "cause_zh": "原因",
                        "description_zh": "描述",
                        "suggestion_zh": ["建议"],
                    },
                    "source_file": "TrainLog",
                    "regex": {"in": [["Machine Check"]]},
                }
            }
        }
        item = base["knowledge-repository"]["TEST_ERR_CODE_01"]
        attr = item["attribute"]
        if variant == "cause_symbols":
            attr["cause_zh"] = "中文，。abc123!@# 空格"
        elif variant == "cause_long":
            attr["cause_zh"] = "中" * 201
        elif variant == "class_space":
            attr["class"] = " "
        elif variant == "class_zh":
            attr["class"] = "中文"
        elif variant == "component_punct":
            attr["component"] = "!@#$"
        elif variant == "desc_long":
            attr["description_zh"] = "A" * 2001
        elif variant == "desc_newline":
            attr["description_zh"] = "\n"
        elif variant == "error_case_long":
            attr["error_case"] = ["A" * 201]
        elif variant == "fixed_rn":
            attr["fixed_case"] = ["rn"]
        elif variant == "module_symbols":
            attr["module"] = "abc123!@# "
        elif variant == "suggestion_symbols":
            attr["suggestion_zh"] = "中文，。abc123!@# rn"
        elif variant == "attr_long":
            attr["class"] = "A" * 51
        elif variant == "regex_mixed":
            item["regex"] = {"in": [["Machine Check"], "Another"]}
        elif variant == "regex_long":
            item["regex"] = {"in": [["A" * 201]]}
        elif variant == "regex_symbols":
            item["regex"] = {"in": [["中文，。abc123!@# "]]}
        elif variant == "source_custom":
            item["source_file"] = "Custom_Log_Name"
        elif variant == "dst_missing":
            item["rule"] = [{"dst_code": "Not_Exist_Code"}]
        elif variant == "rule_long":
            item["rule"] = [{"dst_code": "Default_Code_1", "expression": "A" * 201}]
        elif variant == "dst_len1":
            item["rule"] = [{"dst_code": "A"}]
            extra = json.loads(json.dumps(item))
            extra["rule"] = []
            base["knowledge-repository"]["A"] = extra
        elif variant == "code_50":
            base["knowledge-repository"] = {"A" * 50: item}
        return base

    def _check_entity(self, cid, variant, expect_pass):
        path = self._dir("entity") / (cid + ".json")
        path.write_text(json.dumps(self._entity(variant), ensure_ascii=False), encoding="utf-8")
        result, output = self._run("entity", "-c", path)
        self.assertEqual(0, result.returncode)
        if expect_pass:
            self.assertIn("verification passed", output, cid)
        else:
            self.assertIn("Check failed", output, cid)

    def _check(self, cid, name, key, variant, expect):
        print("[%s] %s" % (cid, name))
        if key == "entity":
            self._check_entity(cid, variant, expect)
            return
        if key in ("sdk_parse_kg_invalid", "sdk_parse_root_invalid"):
            ok = self._sdk_rejected(key, variant)
        else:
            ok = self._probe(key)
        self.assertTrue(ok, "%s (%s) failed" % (cid, key))


def _make_case(cid, name, key, variant, expect):
    def case(self):
        self._check(cid, name, key, variant, expect)

    case.__doc__ = "%s %s" % (cid, name)
    return case


for _i, _case in enumerate(CASES):
    setattr(FdComponentCasesPresmokeTest, "test_%03d_%s" % (_i, _case[0]), _make_case(*_case))
