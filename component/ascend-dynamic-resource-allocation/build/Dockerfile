FROM ubuntu:22.04

RUN useradd -d /home/HwHiAiUser -u 1000 -m -s /usr/sbin/nologin HwHiAiUser && \
    usermod root -s /usr/sbin/nologin

ENV LD_LIBRARY_PATH /usr/local/Ascend/driver/lib64:/usr/local/Ascend/driver/lib64/driver:/usr/local/Ascend/driver/lib64/common

COPY ./npu-kubelet-plugin /usr/local/bin/
COPY ./dpu-kubelet-plugin /usr/local/bin/
COPY ./faultCode.json /usr/local/
COPY ./agreement.txt /usr/local/

RUN chmod 550 /usr/local/bin/npu-kubelet-plugin && \
    chmod 550 /usr/local/bin/dpu-kubelet-plugin && \
    chmod 550 /usr/local/bin && \
    chmod 440 /usr/local/faultCode.json && \
    chmod 440 /usr/local/agreement.txt && \
    chmod 750 /home/HwHiAiUser && \
    echo 'umask 027' >> /etc/profile && \
    echo 'source /etc/profile' >> ~/.bashrc

ENTRYPOINT ["/bin/bash", "-c", "cat /usr/local/agreement.txt; exec /bin/bash"]
