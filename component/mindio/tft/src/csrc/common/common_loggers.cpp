/*
 * Copyright (c) Huawei Technologies Co., Ltd. 2026. All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

#include "common_loggers.h"

#include <atomic>
#include <cstdio>
#include <mutex>
#include <new>

namespace ock {
namespace ttp {

OutLogger *OutLogger::Instance()
{
    static std::atomic<OutLogger *> gLogger{nullptr};
    static std::mutex gMutex;

    OutLogger *logger = gLogger.load(std::memory_order_acquire);
    if (__builtin_expect(logger == nullptr, 0) != 0) {
        std::lock_guard<std::mutex> lock(gMutex);
        logger = gLogger.load(std::memory_order_relaxed);
        if (logger == nullptr) {
            logger = new (std::nothrow) OutLogger();

            if (logger == nullptr) {
                printf("Failed to new OutLogger, probably out of memory");
            }
            gLogger.store(logger, std::memory_order_release);
        }
    }

    return logger;
}

}  // namespace ttp
}  // namespace ock
